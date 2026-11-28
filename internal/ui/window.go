// Package ui is the app's user interface.
package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Window is the main window. It shows either the home view or Settings.
type Window struct {
	fyne.Window
	body           *fyne.Container
	home, settings fyne.CanvasObject
}

// NewWindow creates the main window.
func NewWindow(a fyne.App, updates *Updates) *Window {
	name := a.Metadata().Name
	w := &Window{Window: a.NewWindow(name)}

	wordmark := widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	wordmark.SizeName = theme.SizeNameHeadingText
	settingsButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), w.ShowSettings)
	settingsButton.Importance = widget.LowImportance
	top := container.NewVBox(container.NewBorder(nil, nil, wordmark, settingsButton), widget.NewSeparator())

	w.home = layout.NewSpacer()
	w.settings = settingsView(a, updates, w.ShowHome)
	w.body = container.NewStack(w.home)

	minSize := canvas.NewRectangle(color.Transparent)
	minSize.SetMinSize(fyne.NewSize(640, 480))
	w.SetContent(container.NewStack(minSize, container.NewBorder(top, nil, nil, nil, w.body)))

	// Fyne moves an item labelled exactly "Settings…" into the macOS app
	// menu, so the label isn't translated.
	w.SetMainMenu(fyne.NewMainMenu(fyne.NewMenu(lang.L("File"), fyne.NewMenuItem("Settings…", w.ShowSettings))))
	w.SetMaster()
	w.Resize(fyne.NewSize(960, 640))
	return w
}

// ShowSettings shows the Settings view.
func (w *Window) ShowSettings() {
	w.show(w.settings)
}

// ShowHome shows the home view.
func (w *Window) ShowHome() {
	w.show(w.home)
}

func (w *Window) show(view fyne.CanvasObject) {
	w.body.Objects = []fyne.CanvasObject{view}
	w.body.Refresh()
}
