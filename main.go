package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Quickstart Fyne")
	w.Resize(fyne.NewSize(480, 320))
	w.SetContent(container.NewCenter(widget.NewLabel("Hello, Fastforge + Fyne!")))
	w.ShowAndRun()
}
