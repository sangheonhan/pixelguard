package editor

import (
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
)

// A sample represents one tile outside the selection. Keep alpha-weighted
// sums so that partially visible tiles contribute less to the result.
type sample struct {
	x, y       float64
	r, g, b, a float64
}

func (e *Editor) paint(r image.Rectangle, size int) {
	var samples []sample
	add := func(tile image.Rectangle) {
		if s := e.sample(tile.Intersect(e.original.Bounds())); s.a > 0 {
			samples = append(samples, s)
		}
	}
	for x := r.Min.X; x < r.Max.X; x += size {
		end := min(x+size, r.Max.X)
		add(image.Rect(x, r.Min.Y-size, end, r.Min.Y))
		add(image.Rect(x, r.Max.Y, end, r.Max.Y+size))
	}
	for y := r.Min.Y; y < r.Max.Y; y += size {
		end := min(y+size, r.Max.Y)
		add(image.Rect(r.Min.X-size, y, r.Min.X, end))
		add(image.Rect(r.Max.X, y, r.Max.X+size, end))
	}

	// Stable, low-contrast texture even against a uniform background.
	rng := rand.New(rand.NewPCG(uint64(r.Min.X), uint64(r.Min.Y)))
	for y := r.Min.Y; y < r.Max.Y; y += size {
		for x := r.Min.X; x < r.Max.X; x += size {
			block := image.Rect(x, y, x+size, y+size).Intersect(r)
			c := blockColor(block, samples, rng.IntN(11)-5)
			draw.Draw(e.current, block, image.NewUniform(c), image.Point{}, draw.Src)
		}
	}
}

func (e *Editor) sample(tile image.Rectangle) sample {
	// Only visible original pixels may contribute, never a previous
	// mosaic or the pixels underneath any active selection.
	var covered []image.Rectangle
	for _, r := range e.history {
		if tile.Overlaps(r) {
			covered = append(covered, r)
		}
	}
	s := sample{x: float64(tile.Min.X+tile.Max.X) / 2, y: float64(tile.Min.Y+tile.Max.Y) / 2}
	for y := tile.Min.Y; y < tile.Max.Y; y++ {
	pixels:
		for x := tile.Min.X; x < tile.Max.X; x++ {
			for _, r := range covered {
				if image.Pt(x, y).In(r) {
					continue pixels
				}
			}
			c := e.original.NRGBAAt(x, y)
			a := float64(c.A)
			s.r += float64(c.R) * a
			s.g += float64(c.G) * a
			s.b += float64(c.B) * a
			s.a += a
		}
	}
	return s
}

func blockColor(block image.Rectangle, samples []sample, shade int) color.NRGBA {
	if len(samples) == 0 {
		gray := uint8(128 + shade)
		return color.NRGBA{R: gray, G: gray, B: gray, A: 255}
	}
	x := float64(block.Min.X+block.Max.X) / 2
	y := float64(block.Min.Y+block.Max.Y) / 2
	var r, g, b, a float64
	for _, s := range samples {
		dx, dy := x-s.x, y-s.y
		d2 := dx*dx + dy*dy
		// Favor nearby colors at the edges and blend toward the center.
		weight := 1 / (d2 * d2)
		r += s.r * weight
		g += s.g * weight
		b += s.b * weight
		a += s.a * weight
	}
	channel := func(sum float64) uint8 {
		return uint8(min(255, max(0, int(sum/a+0.5)+shade)))
	}
	return color.NRGBA{R: channel(r), G: channel(g), B: channel(b), A: 255}
}
