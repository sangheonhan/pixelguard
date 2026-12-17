// Package editor keeps a reversible edit history in memory. Only the flattened
// image is ever passed to the file encoder.
package editor

import (
	"image"
	"image/draw"
)

type Editor struct {
	original, current *image.NRGBA
	history           []image.Rectangle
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
	e.history = append(e.history, rect)
	e.repaint(rect)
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
	draw.Draw(e.current, last, e.original, last.Min, draw.Src)
	e.repaint(last)
}

func (e *Editor) repaint(changed image.Rectangle) {
	// A new mask can cover a previous mask's samples. Recompute affected
	// borders, then repaint any later layers they overlap, in history order.
	dirty := changed
	for _, r := range e.history {
		size := max(4, (max(r.Dx(), r.Dy())+19)/20)
		if r.Inset(-size).Overlaps(changed) || r.Overlaps(dirty) {
			e.paint(r, size)
			dirty = dirty.Union(r)
		}
	}
}
