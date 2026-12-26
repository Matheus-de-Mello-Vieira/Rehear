// Command spike checks that the proposed Fyne and Malgo libraries compile
// together on the target Mac. It does not open audio devices.
package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/gen2brain/malgo"
)

func main() {
	_ = malgo.DefaultDeviceConfig(malgo.Capture)
	a := app.NewWithID("com.matheusmv.rehear.spike")
	w := a.NewWindow("Rehear feasibility spike")
	w.SetContent(container.NewVBox(widget.NewLabel("Native compilation and launch check only")))
	w.ShowAndRun()
}
