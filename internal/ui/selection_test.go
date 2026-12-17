package ui

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
)

func TestDragDirections(t *testing.T) {
	v := fit(fyne.NewSize(532, 400), image.Pt(1000, 500))
	if v.origin != fyne.NewPos(16, 75) || v.hit(fyne.NewPos(5, 5), image.Rectangle{}) != 0 {
		t.Fatal("letterboxing")
	}
	a, b := fyne.NewPos(20.25, 90.75), fyne.NewPos(90.75, 150.25)
	for _, pair := range [][2]fyne.Position{{a, b}, {b, a}, {{X: a.X, Y: b.Y}, {X: b.X, Y: a.Y}}, {{X: b.X, Y: a.Y}, {X: a.X, Y: b.Y}}} {
		d := drag{action: create, start: pair[0]}
		if r := d.update(v, pair[1]); r != image.Rect(8, 31, 150, 151) {
			t.Fatalf("rounded inwards: %v", r)
		}
	}
}

func TestHandles(t *testing.T) {
	v := fit(fyne.NewSize(432, 432), image.Pt(400, 400))
	r := image.Rect(100, 100, 300, 300)
	for _, tc := range []struct {
		x, y int
		mode action
		want image.Rectangle
	}{
		{100, 100, left | top, image.Rect(50, 50, 300, 300)},
		{100, 200, left, image.Rect(50, 100, 300, 300)},
		{100, 300, left | bottom, image.Rect(50, 100, 300, 101)},
		{200, 300, bottom, image.Rect(100, 100, 300, 101)},
		{300, 300, right | bottom, image.Rect(100, 100, 101, 101)},
		{300, 200, right, image.Rect(100, 100, 101, 300)},
		{300, 100, right | top, image.Rect(100, 50, 101, 300)},
		{200, 100, top, image.Rect(100, 50, 300, 300)},
		{200, 200, move, image.Rect(0, 0, 200, 200)},
	} {
		p := v.screen(image.Pt(tc.x, tc.y))
		d := drag{v.hit(p, r), p, r}
		got := d.update(v, v.screen(image.Pt(50, 50)))
		if d.action != tc.mode || got != tc.want {
			t.Errorf("at %v: mode %d got %v want %v", p, d.action, got, tc.want)
		}
	}
}
