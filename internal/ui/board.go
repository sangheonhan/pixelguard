package ui

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type board struct {
	widget.BaseWidget
	photo     *canvas.Image
	selection image.Rectangle
	gesture   drag
	hover     action
	locked    bool
	changed   func()
}

func newBoard(changed func()) *board {
	b := &board{photo: &canvas.Image{}, changed: changed}
	b.ExtendBaseWidget(b)
	return b
}

func (b *board) display(img *image.NRGBA) {
	b.photo.Image = img
	b.photo.Refresh()
	b.selectRect(image.Rectangle{})
}

func (b *board) selectRect(r image.Rectangle) {
	b.selection = r
	b.Refresh()
	b.changed()
}

func (b *board) view() viewport {
	return fit(b.Size(), b.photo.Image.Bounds().Size())
}

func (b *board) hit(p fyne.Position) action {
	if b.locked || b.photo.Image == nil {
		return 0
	}
	return b.view().hit(p, b.selection)
}

func (b *board) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary {
		b.gesture = drag{b.hit(ev.Position), ev.Position, b.selection}
	}
}

func (b *board) Dragged(ev *fyne.DragEvent) {
	if b.locked || b.gesture.action == 0 {
		return
	}
	r := b.gesture.update(b.view(), ev.Position)
	if r != b.selection {
		b.selectRect(r)
	}
}

func (b *board) MouseUp(*desktop.MouseEvent)       { b.DragEnd() }
func (b *board) DragEnd()                          { b.gesture = drag{} }
func (b *board) MouseIn(ev *desktop.MouseEvent)    { b.MouseMoved(ev) }
func (b *board) MouseMoved(ev *desktop.MouseEvent) { b.hover = b.hit(ev.Position) }
func (b *board) MouseOut()                         { b.hover = 0 }

func (b *board) Cursor() desktop.Cursor {
	switch b.hover {
	case left, right:
		return desktop.HResizeCursor
	case top, bottom:
		return desktop.VResizeCursor
	case top | left, bottom | right:
		return desktop.NWSEResizeCursor
	case top | right, bottom | left:
		return desktop.NESWResizeCursor
	case move:
		return desktop.PointerCursor
	case create:
		return desktop.CrosshairCursor
	}
	return desktop.DefaultCursor
}

type boardRenderer struct {
	b       *board
	objects []fyne.CanvasObject
}

func (b *board) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{R: 23, G: 26, B: 32, A: 255})
	r := &boardRenderer{b: b, objects: []fyne.CanvasObject{bg, b.photo}}
	for _, c := range []color.Color{color.Black, color.White} {
		box := canvas.NewRectangle(color.Transparent)
		box.StrokeColor, box.StrokeWidth = c, 1.5
		r.objects = append(r.objects, box)
	}
	for range 8 {
		h := canvas.NewRectangle(color.White)
		h.StrokeColor, h.StrokeWidth = color.Black, 1.5
		h.CornerRadius = 2
		r.objects = append(r.objects, h)
	}
	r.Layout(b.Size())
	return r
}

func (r *boardRenderer) Layout(s fyne.Size) {
	r.objects[0].Resize(s)
	b := r.b
	if b.photo.Image == nil {
		b.photo.Hide()
	} else {
		v := fit(s, b.photo.Image.Bounds().Size())
		b.photo.Move(v.origin)
		b.photo.Resize(v.size)
		b.photo.Show()
	}
	if b.selection.Empty() {
		for _, o := range r.objects[2:] {
			o.Hide()
		}
		return
	}
	v := fit(s, b.photo.Image.Bounds().Size())
	a, z := v.screen(b.selection.Min), v.screen(b.selection.Max)
	for i, box := range r.objects[2:4] {
		off := float32(3) - float32(i)*1.5
		box.Move(fyne.NewPos(a.X-off, a.Y-off))
		box.Resize(fyne.NewSize(z.X-a.X+2*off, z.Y-a.Y+2*off))
		box.Show()
	}
	mx, my := (a.X+z.X)/2, (a.Y+z.Y)/2
	points := []fyne.Position{a, {X: mx, Y: a.Y}, {X: z.X, Y: a.Y}, {X: z.X, Y: my}, z, {X: mx, Y: z.Y}, {X: a.X, Y: z.Y}, {X: a.X, Y: my}}
	for i, h := range r.objects[4:] {
		h.Move(fyne.NewPos(points[i].X-4.5, points[i].Y-4.5))
		h.Resize(fyne.NewSize(9, 9))
		h.Show()
	}
}

func (r *boardRenderer) Refresh()                     { r.Layout(r.b.Size()); canvas.Refresh(r.b) }
func (r *boardRenderer) MinSize() fyne.Size           { return fyne.NewSize(420, 300) }
func (r *boardRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *boardRenderer) Destroy()                     {}
