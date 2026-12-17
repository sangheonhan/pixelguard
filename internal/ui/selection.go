package ui

import (
	"image"
	"math"

	"fyne.io/fyne/v2"
)

// Keep selections in source pixels. Only the view changes on window resize.
type viewport struct {
	origin fyne.Position
	size   fyne.Size
	pixels image.Point
}

func fit(area fyne.Size, pixels image.Point) viewport {
	const padding = 16
	w, h := float32(pixels.X), float32(pixels.Y)
	scale := min(max(1, area.Width-padding*2)/w, max(1, area.Height-padding*2)/h)
	size := fyne.NewSize(w*scale, h*scale)
	return viewport{
		origin: fyne.NewPos((area.Width-size.Width)/2, (area.Height-size.Height)/2),
		size:   size, pixels: pixels,
	}
}

func (v viewport) screen(p image.Point) fyne.Position {
	return fyne.NewPos(v.origin.X+float32(p.X)*v.size.Width/float32(v.pixels.X),
		v.origin.Y+float32(p.Y)*v.size.Height/float32(v.pixels.Y))
}

func (v viewport) source(p fyne.Position) (float64, float64) {
	x := float64(p.X-v.origin.X) / float64(v.size.Width)
	y := float64(p.Y-v.origin.Y) / float64(v.size.Height)
	return min(1, max(0, x)) * float64(v.pixels.X), min(1, max(0, y)) * float64(v.pixels.Y)
}

type action uint8

const (
	left action = 1 << iota
	right
	top
	bottom
	move
	create
)

func (v viewport) hit(p fyne.Position, r image.Rectangle) action {
	if !r.Empty() {
		a, b := v.screen(r.Min), v.screen(r.Max)
		const tolerance = 6
		if p.X >= a.X-tolerance && p.X <= b.X+tolerance && p.Y >= a.Y-tolerance && p.Y <= b.Y+tolerance {
			var edges action
			if p.X <= a.X+tolerance && p.X < (a.X+b.X)/2 {
				edges |= left
			} else if p.X >= b.X-tolerance {
				edges |= right
			}
			if p.Y <= a.Y+tolerance && p.Y < (a.Y+b.Y)/2 {
				edges |= top
			} else if p.Y >= b.Y-tolerance {
				edges |= bottom
			}
			if edges == 0 {
				return move
			}
			return edges
		}
	}
	if p.X < v.origin.X || p.Y < v.origin.Y || p.X > v.origin.X+v.size.Width || p.Y > v.origin.Y+v.size.Height {
		return 0
	}
	return create
}

type drag struct {
	action  action
	start   fyne.Position
	initial image.Rectangle
}

func (d drag) update(v viewport, pos fyne.Position) image.Rectangle {
	x, y := v.source(pos)
	sx, sy := v.source(d.start)
	r := d.initial
	switch d.action {
	case create:
		if x == sx || y == sy {
			return image.Rectangle{}
		}
		return image.Rect(int(math.Floor(min(sx, x))), int(math.Floor(min(sy, y))),
			int(math.Ceil(max(sx, x))), int(math.Ceil(max(sy, y))))
	case move:
		dx := min(v.pixels.X-r.Max.X, max(-r.Min.X, int(math.Round(x-sx))))
		dy := min(v.pixels.Y-r.Max.Y, max(-r.Min.Y, int(math.Round(y-sy))))
		return r.Add(image.Pt(dx, dy))
	default:
		if d.action&left != 0 {
			r.Min.X = min(r.Max.X-1, int(math.Floor(x)))
		}
		if d.action&right != 0 {
			r.Max.X = max(r.Min.X+1, int(math.Ceil(x)))
		}
		if d.action&top != 0 {
			r.Min.Y = min(r.Max.Y-1, int(math.Floor(y)))
		}
		if d.action&bottom != 0 {
			r.Max.Y = max(r.Min.Y+1, int(math.Ceil(y)))
		}
		return r
	}
}
