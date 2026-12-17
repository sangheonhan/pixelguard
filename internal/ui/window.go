package ui

import (
	"fmt"
	"image"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"pixelguard/internal/editor"
	"pixelguard/internal/imageio"
)

type window struct {
	win                     fyne.Window
	dispatch                func(func())
	board                   *board
	open, apply, undo, save *widget.Button
	status, detail          *widget.Label
	welcome                 fyne.CanvasObject
	source                  imageio.Source
	edit                    *editor.Editor
	dirty                   bool
}

func Run(a fyne.App, path string) {
	w := newWindow(a.NewWindow("PixelGuard"))
	w.win.Resize(fyne.NewSize(1080, 760))
	w.win.CenterOnScreen()
	w.win.Show()
	if path == "" {
		w.choose()
	} else {
		w.load(path)
	}
	a.Run()
}

func newWindow(win fyne.Window) *window {
	w := &window{win: win, dispatch: fyne.Do}
	win.SetPadded(false)
	w.board = newBoard(w.update)
	w.open = widget.NewButtonWithIcon("열기", theme.FolderOpenIcon(), w.choose)
	w.apply = widget.NewButtonWithIcon("픽셀화  P", theme.GridIcon(), w.pixelate)
	w.apply.Importance = widget.HighImportance
	w.undo = widget.NewButtonWithIcon("실행 취소", theme.ContentUndoIcon(), w.revert)
	w.save = widget.NewButtonWithIcon("사본 저장  S", theme.DocumentSaveIcon(), w.export)
	w.status = widget.NewLabel("JPEG 또는 PNG 파일을 선택하세요.")
	w.status.Truncation = fyne.TextTruncateEllipsis
	w.detail = widget.NewLabel("")
	brand := widget.NewLabelWithStyle("PixelGuard", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	tools := container.NewHBox(brand, widget.NewSeparator(), w.open, w.undo, w.apply)
	header := container.NewPadded(container.NewBorder(nil, nil, tools, w.save))
	footer := container.NewPadded(container.NewBorder(nil, nil, nil, w.detail, w.status))
	w.welcome = container.NewCenter(widget.NewButtonWithIcon("이미지 열기", theme.MediaPhotoIcon(), w.choose))
	win.SetContent(container.NewBorder(header, footer, nil, nil, container.NewStack(w.board, w.welcome)))
	w.update()

	c := win.Canvas()
	c.SetOnTypedKey(w.key)
	c.AddShortcut(&fyne.ShortcutUndo{}, func(fyne.Shortcut) { w.revert() })
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyO, Modifier: fyne.KeyModifierShortcutDefault}, func(fyne.Shortcut) { w.choose() })
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}, func(fyne.Shortcut) { w.export() })
	win.SetOnDropped(func(_ fyne.Position, files []fyne.URI) {
		if len(files) == 1 && files[0].Scheme() == "file" && w.ready() {
			w.confirmDiscard(func() { w.load(files[0].Path()) })
		}
	})
	win.SetCloseIntercept(func() {
		if !w.board.locked {
			w.confirmDiscard(win.Close)
		}
	})
	return w
}

func (w *window) ready() bool {
	return !w.board.locked && w.win.Canvas().Overlays().Top() == nil
}

func (w *window) key(e *fyne.KeyEvent) {
	if !w.ready() {
		return
	}
	switch e.Name {
	case fyne.KeyP:
		w.pixelate()
	case fyne.KeyS:
		w.export()
	case fyne.KeyEscape:
		w.board.DragEnd()
		w.board.selectRect(image.Rectangle{})
	}
}

func setEnabled(b *widget.Button, enabled bool) {
	if enabled {
		b.Enable()
	} else {
		b.Disable()
	}
}

func (w *window) update() {
	enabled := !w.board.locked
	hasEdits := w.edit != nil && w.edit.Count() > 0
	r := w.board.selection
	setEnabled(w.open, enabled)
	setEnabled(w.apply, enabled && !r.Empty())
	setEnabled(w.undo, enabled && hasEdits)
	setEnabled(w.save, enabled && hasEdits && r.Empty())
	if w.edit == nil {
		return
	}
	size := w.edit.Image().Bounds().Size()
	w.detail.SetText(fmt.Sprintf("%d × %d px   ·   %d곳 적용", size.X, size.Y, w.edit.Count()))
	if !r.Empty() {
		w.status.SetText(fmt.Sprintf("선택 %d × %d px    ·    P  픽셀화    ·    Esc  선택 해제", r.Dx(), r.Dy()))
	} else if hasEdits {
		w.status.SetText("다른 영역을 드래그하거나 S 키로 사본을 저장하세요.")
	} else {
		w.status.SetText("가릴 부분을 드래그한 뒤 P 키를 누르세요.")
	}
}

func (w *window) busy(locked bool) {
	w.board.locked = locked
	w.board.DragEnd()
	w.update()
}

func (w *window) confirmDiscard(next func()) {
	if !w.dirty {
		next()
		return
	}
	d := dialog.NewConfirm("저장하지 않은 변경 사항", "편집 내용을 저장하지 않고 계속할까요?", func(ok bool) {
		if ok {
			next()
		}
	}, w.win)
	d.SetDismissText("취소")
	d.SetConfirmText("계속")
	d.Show()
}

func (w *window) choose() {
	if !w.ready() {
		return
	}
	w.confirmDiscard(func() {
		d := dialog.NewFileOpen(func(f fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w.win)
				return
			}
			if f == nil {
				return
			}
			path := f.URI().Path()
			f.Close()
			w.load(path)
		}, w.win)
		d.SetTitleText("이미지 열기")
		d.SetConfirmText("열기")
		d.SetDismissText("취소")
		d.SetFilter(storage.NewExtensionFileFilter([]string{".png", ".jpg", ".jpeg"}))
		d.Show()
	})
}

func (w *window) load(path string) {
	w.busy(true)
	w.status.SetText("이미지를 여는 중…")
	go func() {
		src, pixels, err := imageio.Open(path)
		w.dispatch(func() {
			w.busy(false)
			if err != nil {
				w.status.SetText("파일을 열 수 없습니다.")
				dialog.ShowError(err, w.win)
				return
			}
			w.source, w.edit, w.dirty = src, editor.New(pixels), false
			w.win.SetTitle(filepath.Base(src.Path) + " — PixelGuard")
			w.welcome.Hide()
			w.board.display(pixels)
		})
	}()
}

func (w *window) pixelate() {
	if !w.ready() || w.edit == nil || w.board.selection.Empty() {
		return
	}
	w.board.DragEnd()
	w.edit.Apply(w.board.selection)
	w.dirty = true
	w.board.display(w.edit.Image())
}

func (w *window) revert() {
	if !w.ready() || w.edit == nil || w.edit.Count() == 0 {
		return
	}
	w.board.DragEnd()
	w.edit.Undo()
	w.dirty = w.edit.Count() > 0
	w.board.display(w.edit.Image())
}

func (w *window) export() {
	if !w.ready() || w.edit == nil {
		return
	}
	if !w.board.selection.Empty() {
		w.status.SetText("선택 영역을 P 키로 먼저 픽셀화하거나 Esc 키로 해제하세요.")
		return
	}
	if w.edit.Count() == 0 {
		w.status.SetText("저장하려면 먼저 영역을 픽셀화하세요.")
		return
	}
	w.busy(true)
	w.status.SetText("원본 용량에 맞춰 사본을 저장하는 중…")
	src, pixels := w.source, w.edit.Image()
	go func() {
		result, err := src.Save(pixels)
		w.dispatch(func() {
			w.busy(false)
			if err != nil {
				dialog.ShowError(err, w.win)
				return
			}
			w.dirty = false
			w.status.SetText(fmt.Sprintf("저장 완료   %s   ·   %d B → %d B", filepath.Base(result.Path), src.Size, result.Size))
		})
	}()
}
