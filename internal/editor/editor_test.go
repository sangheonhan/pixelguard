package editor

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func fill(img *image.NRGBA, rect image.Rectangle, c color.NRGBA) {
	draw.Draw(img, rect, image.NewUniform(c), image.Point{}, draw.Src)
}

func TestMaskIndependentOfHiddenPixels(t *testing.T) {
	bounds := image.Rect(0, 0, 81, 47)
	r := image.Rect(7, 3, 78, 46)
	for _, bg := range []color.NRGBA{
		{224, 170, 130, 255}, {255, 255, 255, 255}, {4, 9, 18, 255},
	} {
		first, second := image.NewNRGBA(bounds), image.NewNRGBA(bounds)
		fill(first, bounds, bg)
		fill(second, bounds, bg)
		fill(first, r, color.NRGBA{255, 0, 0, 255})
		fill(second, r, color.NRGBA{})
		a, b := New(first), New(second)
		a.Apply(r)
		b.Apply(r)
		if !bytes.Equal(a.Image().Pix, b.Image().Pix) {
			t.Fatal("hidden colors or alpha affected the mosaic")
		}
		colors := make(map[color.NRGBA]bool)
		for y := range bounds.Dy() {
			for x := range bounds.Dx() {
				c := a.Image().NRGBAAt(x, y)
				if !image.Pt(x, y).In(r) {
					if c != bg {
						t.Fatalf("modified outside mask at %d,%d", x, y)
					}
					continue
				}
				if c.A != 255 || !near(c.R, bg.R) || !near(c.G, bg.G) || !near(c.B, bg.B) {
					t.Fatalf("unexpected color %v on %v", c, bg)
				}
				colors[c] = true
			}
		}
		if len(colors) < 2 {
			t.Fatalf("missing texture on %v", bg)
		}
	}
}

func near(a, b uint8) bool {
	return max(a, b)-min(a, b) <= 5
}

func TestMaskFollowsSurroundingColors(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	fill(src, image.Rect(0, 0, 100, 50), color.NRGBA{75, 160, 230, 255})
	fill(src, image.Rect(0, 50, 100, 100), color.NRGBA{65, 155, 45, 255})
	r := image.Rect(10, 10, 90, 90)
	fill(src, r, color.NRGBA{255, 0, 0, 255})
	e := New(src)
	e.Apply(r)
	top, mid, bottom := e.Image().NRGBAAt(50, 10), e.Image().NRGBAAt(50, 50), e.Image().NRGBAAt(50, 89)
	if top.B < 210 || bottom.B > 65 || mid.B < 95 || mid.B > 175 {
		t.Fatalf("expected sky to blend into grass: %v %v %v", top, mid, bottom)
	}
	if e.Image().NRGBAAt(53, 13) != top {
		t.Fatal("color changed within a block")
	}
}

func TestMaskTransparencyAndFallback(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 1, 4))
	src.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 255})
	src.SetNRGBA(0, 3, color.NRGBA{0, 0, 255, 85})
	e := New(src)
	e.Apply(image.Rect(0, 1, 1, 3))
	if c := e.Image().NRGBAAt(0, 1); !near(c.R, 191) || !near(c.B, 64) || c.A != 255 {
		t.Fatalf("expected alpha-weighted colors: %v", c)
	}

	src = image.NewNRGBA(image.Rect(0, 0, 10, 10))
	fill(src, src.Bounds(), color.NRGBA{255, 0, 0, 0})
	src.SetNRGBA(5, 5, color.NRGBA{0, 255, 0, 255})
	for _, r := range []image.Rectangle{image.Rect(5, 5, 6, 6), src.Bounds()} {
		e := New(src)
		e.Apply(r)
		if c := e.Image().NRGBAAt(5, 5); !near(c.R, 128) || c.R != c.G || c.G != c.B || c.A != 255 {
			t.Fatalf("expected opaque neutral fallback for %v: %v", r, c)
		}
	}
}

func TestMaskExcludesAllActiveSelections(t *testing.T) {
	first := image.Rect(8, 8, 48, 40)
	for _, next := range []image.Rectangle{
		image.Rect(48, 15, 65, 33), // shares a border
		image.Rect(50, 15, 65, 33), // covers only part of a sample tile
		image.Rect(38, 15, 65, 33), // overlaps
	} {
		makeEditor := func(secret color.NRGBA) *Editor {
			src := image.NewNRGBA(image.Rect(0, 0, 80, 48))
			fill(src, src.Bounds(), color.NRGBA{80, 165, 211, 255})
			fill(src, first, secret)
			fill(src, next, secret)
			e := New(src)
			e.Apply(first)
			return e
		}
		a := makeEditor(color.NRGBA{255, 0, 0, 255})
		b := makeEditor(color.NRGBA{0, 255, 0, 255})
		before := bytes.Clone(a.Image().Pix)
		if a.Image().NRGBAAt(47, 24) == b.Image().NRGBAAt(47, 24) {
			t.Fatal("the first mosaic should initially sample the neighboring area")
		}
		a.Apply(next)
		b.Apply(next)
		if !bytes.Equal(a.Image().Pix, b.Image().Pix) {
			t.Fatalf("mosaic retained hidden colors after masking %v", next)
		}
		a.Undo()
		if !bytes.Equal(a.Image().Pix, before) {
			t.Fatalf("undo did not restore neighboring colors for %v", next)
		}
	}
}

func TestUndoOverlapsAndClip(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	e := New(src)
	e.Apply(image.Rect(101, 101, 105, 105))
	if e.Count() != 0 {
		t.Fatal("empty edit was recorded")
	}
	e.Apply(image.Rect(-10, -10, 73, 73))
	first := bytes.Clone(e.Image().Pix)
	e.Apply(image.Rect(10, 10, 85, 85))
	e.Apply(image.Rect(20, 20, 120, 120))
	if e.Count() != 3 || e.Image().NRGBAAt(99, 99).A != 255 {
		t.Fatal("clipping failed")
	}
	e.Undo()
	e.Undo()
	if !bytes.Equal(e.Image().Pix, first) {
		t.Fatal("prior mosaic was changed")
	}
	e.Undo()
	e.Undo()
	if e.Count() != 0 || !bytes.Equal(e.Image().Pix, make([]byte, len(src.Pix))) {
		t.Fatal("original not restored")
	}
}
