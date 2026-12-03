package main

import (
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("OPENautoclicker")

	var running atomic.Bool

	intervalEntry := widget.NewEntry()
	intervalEntry.SetText("100") // milliseconds between clicks
	intervalEntry.SetPlaceHolder("Interval (ms)")

	buttonSelect := widget.NewSelect([]string{"Left", "Right", "Middle"}, nil)
	buttonSelect.SetSelected("Left")

	status := widget.NewLabel("Status: Stopped")

	var toggleBtn *widget.Button
	toggleBtn = widget.NewButton("Start", func() {
		if running.Load() {
			running.Store(false)
			toggleBtn.SetText("Start")
			status.SetText("Status: Stopped")
			return
		}

		ms, err := strconv.Atoi(intervalEntry.Text)
		if err != nil || ms < 1 {
			status.SetText("Status: Enter ms >= 1")
			return
		}

		btn := buttonSelect.Selected
		running.Store(true)
		toggleBtn.SetText("Stop")
		status.SetText(fmt.Sprintf("Status: Clicking (%s, %dms)", btn, ms))

		go func(delay time.Duration, mouseBtn string) {
			ticker := time.NewTicker(delay)
			defer ticker.Stop()

			for range ticker.C {
				if !running.Load() {
					return
				}
				_ = sendClick(mouseBtn)
			}
		}(time.Duration(ms)*time.Millisecond, btn)
	})

	w.SetContent(container.NewVBox(
		widget.NewLabel("OPENautoclicker"),
		intervalEntry,
		buttonSelect,
		toggleBtn,
		status,
	))
	w.ShowAndRun()
}