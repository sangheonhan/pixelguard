package ui

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"pixelguard/internal/imageio"
)

func TestWindowWorkflow(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := newWindow(a.NewWindow("PixelGuard"))
	defer w.win.Close()
	w.win.Resize(fyne.NewSize(900, 700))
	w.win.Show()

	// Run asynchronous completion callbacks on the test thread.
	callbacks := make(chan func(), 1)
	w.dispatch = func(f func()) { callbacks <- f }
	finish := func() {
		t.Helper()
		select {
		case f := <-callbacks:
			f()
		case <-time.After(5 * time.Second):
			t.Fatal("no file operation completed")
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "test.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	selection := image.Rect(32, 32, 192, 208)
	sky := color.NRGBA{R: 90, G: 170, B: 230, A: 255}
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := selection.Min.Y; y < selection.Max.Y; y++ {
		start := img.PixOffset(selection.Min.X, y)
		randBytes := img.Pix[start : start+selection.Dx()*4]
		for i := range randBytes {
			randBytes[i] = uint8(rand.Uint32())
		}
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	w.load(path)
	finish()
	if w.edit == nil {
		t.Fatal("failed to load")
	}
	key := func(k fyne.KeyName) { w.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: k}) }
	dragTo := func(from, to image.Point) {
		v := w.board.view()
		w.board.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: v.screen(from)}})
		w.board.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: v.screen(to)}})
		w.board.DragEnd()
	}
	dragTo(image.Pt(32, 32), image.Pt(128, 128))
	w.win.Resize(fyne.NewSize(720, 500))
	dragTo(image.Pt(128, 128), image.Pt(192, 208))
	if w.board.selection != selection || w.apply.Disabled() {
		t.Fatalf("resize %v", w.board.selection)
	}
	key(fyne.KeyP)
	if w.edit.Count() != 1 || !w.board.selection.Empty() || w.save.Disabled() {
		t.Fatal("P did not commit")
	}
	dragTo(image.Pt(4, 4), image.Pt(20, 20))
	key(fyne.KeyS)
	if w.board.locked || !w.save.Disabled() {
		t.Fatal("saved with an uncommitted selection")
	}
	key(fyne.KeyEscape)
	key(fyne.KeyS)
	finish()
	_, out, err := imageio.Open(filepath.Join(dir, "test_pixelated.png"))
	if err != nil {
		t.Fatal(err)
	}
	for y := range 256 {
		for x := range 256 {
			c := out.NRGBAAt(x, y)
			if image.Pt(x, y).In(selection) {
				if c != w.edit.Image().NRGBAAt(x, y) || c.A != 255 || c.B < sky.B-5 || c.R > sky.R+5 {
					t.Fatalf("unexpected mosaic color at %d,%d: %v", x, y, c)
				}
			} else if c != img.NRGBAAt(x, y) {
				t.Fatalf("changed outside at %d,%d", x, y)
			}
		}
	}
	test.Tap(w.undo)
	if w.edit.Count() != 0 || !w.save.Disabled() {
		t.Fatal("undo failed")
	}
}
