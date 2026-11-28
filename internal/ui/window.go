// Package ui is the app's user interface.
package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/changelog"
	"github.com/psrpinto/roger-companion/internal/ui/settings"
)

// Window is the main window. It shows the home view, Settings or the
// release notes.
type Window struct {
	fyne.Window
	app            fyne.App
	updates        *settings.Updates
	releases       []changelog.Release
	body           *fyne.Container
	home, settings fyne.CanvasObject
	// updateDot marks the settings button while a new version is waiting.
	updateDot *canvas.Rectangle
}

// NewWindow creates the main window. changes is the app's CHANGELOG.md.
func NewWindow(a fyne.App, updates *settings.Updates, changes string) *Window {
	name := a.Metadata().Name
	w := &Window{Window: a.NewWindow(name), app: a, updates: updates, releases: changelog.Parse(changes)}

	wordmark := widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	wordmark.SizeName = theme.SizeNameHeadingText
	settingsButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), w.ShowSettings)
	settingsButton.Importance = widget.LowImportance
	// The dot is transparent rather than hidden: box layouts give hidden
	// objects no size, and showing one doesn't lay its parents out again.
	w.updateDot = canvas.NewRectangle(color.Transparent)
	w.updateDot.SetMinSize(fyne.NewSquareSize(8))
	w.updateDot.CornerRadius = 4
	settingsCorner := container.NewStack(settingsButton, container.NewPadded(container.NewVBox(container.NewHBox(layout.NewSpacer(), w.updateDot))))
	top := container.NewVBox(container.NewBorder(nil, nil, wordmark, settingsCorner), widget.NewSeparator())

	w.home = layout.NewSpacer()
	w.settings = settings.NewView(a, updates, w.ShowHome)
	w.body = container.NewStack(w.home)

	minSize := canvas.NewRectangle(color.Transparent)
	minSize.SetMinSize(fyne.NewSize(640, 480))
	w.SetContent(container.NewStack(minSize, container.NewBorder(top, nil, nil, nil, w.body)))

	// Fyne moves an item labelled exactly "Settings…" into the macOS app
	// menu, so the label isn't translated.
	settingsItem := fyne.NewMenuItem("Settings…", w.ShowSettings)
	settingsItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyComma, Modifier: fyne.KeyModifierShortcutDefault}
	w.Canvas().AddShortcut(settingsItem.Shortcut, func(fyne.Shortcut) { w.ShowSettings() })
	w.SetMainMenu(fyne.NewMainMenu(fyne.NewMenu(lang.L("File"), settingsItem)))
	w.SetMaster()
	w.Resize(fyne.NewSize(960, 640))
	return w
}

// ShowSettings shows the Settings view.
func (w *Window) ShowSettings() {
	w.show(w.settings)
}

// ShowReleaseNotes shows the release notes. It builds them again each time,
// so they include an update found since.
func (w *Window) ShowReleaseNotes() {
	w.show(settings.NewReleaseNotes(w.app.Metadata().Version, w.releases, w.updates, w.ShowSettings))
}

// ShowHome shows the home view.
func (w *Window) ShowHome() {
	w.show(w.home)
}

// SetUpdateAvailable shows or hides the dot that marks a new version on the
// settings button.
func (w *Window) SetUpdateAvailable(available bool) {
	w.updateDot.FillColor = color.Transparent
	if available {
		w.updateDot.FillColor = theme.Color(theme.ColorNamePrimary)
	}
	w.updateDot.Refresh()
}

func (w *Window) show(view fyne.CanvasObject) {
	w.body.Objects = []fyne.CanvasObject{view}
	w.body.Refresh()
}
