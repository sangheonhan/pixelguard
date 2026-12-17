package editor

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestMaskIndependentOfSource(t *testing.T) {
	bounds := image.Rect(0, 0, 81, 47)
	first, second := image.NewNRGBA(bounds), image.NewNRGBA(bounds)
	red := color.NRGBA{255, 0, 0, 255}
	draw.Draw(first, bounds, image.NewUniform(red), image.Point{}, draw.Src)
	m := mask{image.Rect(7, 3, 78, 46), 42}
	m.paint(first)
	m.paint(second)
	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			p := image.Pt(x, y)
			a, b := first.NRGBAAt(p.X, p.Y), second.NRGBAAt(p.X, p.Y)
			if p.In(m.rect) {
				if a != b || a.A != 255 || a.R != a.G || a.G != a.B {
					t.Fatalf("not masked at %v: %v %v", p, a, b)
				}
			} else if a != red || b != (color.NRGBA{}) {
				t.Fatalf("modified outside mask at %v", p)
			}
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
