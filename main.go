package main

import (
	"os"

	"fyne.io/fyne/v2/app"

	"pixelguard/internal/ui"
)

func main() {
	a := app.NewWithID("local.pixelguard.editor")
	var path string
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	ui.Run(a, path)
}
