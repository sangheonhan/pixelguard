package main

import (
	_ "embed"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"pixelguard/internal/ui"
)

//go:embed assets/PixelGuard.png
var iconPNG []byte

func main() {
	a := app.NewWithID("local.pixelguard.editor")
	a.SetIcon(fyne.NewStaticResource("PixelGuard.png", iconPNG))
	var path string
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	ui.Run(a, path)
}
