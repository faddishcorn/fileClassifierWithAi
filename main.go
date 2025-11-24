package main

import (
	"fileClassifierWithAi/gui"
	"os"

	"fyne.io/fyne/v2/app"
)

func main() {
	os.Setenv("FYNE_GRAPHICS_DRIVER", "software")
	a := app.New()
	gui.ShowGui(a)
	a.Run()
}
