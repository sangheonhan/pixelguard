// Package editor keeps a reversible edit history in memory. Only the flattened
// image is ever passed to the file encoder.
package editor

import (
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
)

type mask struct {
	rect image.Rectangle
	seed uint64
}

type Editor struct {
	original, current *image.NRGBA
	history           []mask
}

func New(src *image.NRGBA) *Editor {
	return &Editor{original: src, current: src}
}

func (e *Editor) Image() *image.NRGBA { return e.current }
func (e *Editor) Count() int          { return len(e.history) }

func (e *Editor) Apply(rect image.Rectangle) {
	rect = rect.Intersect(e.original.Bounds())
	if rect.Empty() {
		return
	}
	if e.current == e.original {
		e.current = image.NewNRGBA(e.original.Bounds())
		draw.Draw(e.current, e.current.Bounds(), e.original, e.original.Bounds().Min, draw.Src)
	}
	m := mask{rect, rand.Uint64()}
	m.paint(e.current)
	e.history = append(e.history, m)
}

func (e *Editor) Undo() {
	if len(e.history) == 0 {
		return
	}
	last := e.history[len(e.history)-1]
	e.history = e.history[:len(e.history)-1]
	if len(e.history) == 0 {
		e.current = e.original
		return
	}
	// Replaying the same seeds restores overlaps without storing a bitmap per edit.
	draw.Draw(e.current, last.rect, e.original, last.rect.Min, draw.Src)
	for _, m := range e.history {
		m.paint(e.current)
	}
}

func (m mask) paint(dst *image.NRGBA) {
	// Never sample pixels, even for the partially covered blocks at the edges.
	r := m.rect
	size := max(4, (max(r.Dx(), r.Dy())+19)/20)
	rng := rand.New(rand.NewPCG(m.seed, 0))
	for y := r.Min.Y; y < r.Max.Y; y += size {
		for x := r.Min.X; x < r.Max.X; x += size {
			shade := uint8(48 + 20*rng.IntN(8))
			block := image.Rect(x, y, x+size, y+size).Intersect(r)
			draw.Draw(dst, block, image.NewUniform(color.NRGBA{shade, shade, shade, 255}), image.Point{}, draw.Src)
		}
	}
}
