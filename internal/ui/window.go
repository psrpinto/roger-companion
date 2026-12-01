// Package ui is the app's user interface.
package ui

import (
	"context"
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
	"github.com/psrpinto/roger-companion/internal/mpc"
	"github.com/psrpinto/roger-companion/internal/permission"
	"github.com/psrpinto/roger-companion/internal/ui/devices"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
	"github.com/psrpinto/roger-companion/internal/ui/settings"
	"github.com/psrpinto/roger-companion/internal/ui/shell"
)

// Window is the main window. It shows the home view, which says how to
// connect an MPC until the app is connected and then runs a shell on it, the
// devices, Settings or the release notes.
type Window struct {
	fyne.Window
	app      fyne.App
	updates  *settings.Updates
	releases []changelog.Release
	body     *fyne.Container
	settings fyne.CanvasObject
	devices  *devices.Screen
	// permissions is the Permissions section of Settings, or nil on systems
	// that ask for none.
	permissions *permissions.Status
	// hide stops what the view shown does while it shows, if anything.
	hide func()
	// back leaves the view shown, or is nil on the home view.
	back     func()
	backItem *fyne.MenuItem
	// title is the back button and the view's name, shown instead of the
	// wordmark on every view but home. bar is laid out again when they swap.
	bar, title *fyne.Container
	titleName  *widget.Label
	wordmark   *widget.Label
	// updateDot marks the settings button while a new version is waiting.
	updateDot *canvas.Rectangle
	// devicesButton shows the active device's name, and whether the app is
	// connected to it.
	devicesButton *devices.Button
}

// NewWindow creates the main window. changes is the app's CHANGELOG.md. The
// window looks for devices only while it shows them, connects to the active
// device, and stops both once ctx is done.
func NewWindow(ctx context.Context, a fyne.App, updates *settings.Updates, changes string) *Window {
	name := a.Metadata().Name
	w := &Window{Window: a.NewWindow(name), app: a, updates: updates, releases: changelog.Parse(changes)}

	w.wordmark = widget.NewLabelWithStyle(name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	w.wordmark.SizeName = theme.SizeNameHeadingText
	w.wordmark.Importance = widget.HighImportance
	settingsButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), w.ShowSettings)
	settingsButton.Importance = widget.LowImportance
	// The dot is transparent rather than hidden: box layouts give hidden
	// objects no size, and showing one doesn't lay its parents out again.
	w.updateDot = canvas.NewRectangle(color.Transparent)
	w.updateDot.SetMinSize(fyne.NewSquareSize(8))
	w.updateDot.CornerRadius = 4
	settingsCorner := container.NewStack(settingsButton, container.NewPadded(container.NewVBox(container.NewHBox(layout.NewSpacer(), w.updateDot))))
	w.devicesButton = devices.NewButton(w.ShowDevices)
	backButton := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), w.goBack)
	backButton.Importance = widget.LowImportance
	w.titleName = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	w.titleName.SizeName = theme.SizeNameHeadingText
	// The button centres its icon in the bar, but the heading's glyphs sit
	// below the middle of their line, so the arrow is moved down to them.
	lowered := layout.NewCustomPaddedLayout(theme.Padding(), 0, 0, 0)
	w.title = container.NewHBox(container.New(lowered, backButton), w.titleName)
	w.bar = container.NewBorder(nil, nil, container.NewStack(w.wordmark, w.title), container.NewHBox(w.devicesButton, settingsCorner))
	top := container.NewVBox(w.bar, widget.NewSeparator())

	w.devices = devices.New(ctx, a, w.setDevice, w.ShowDevices, shell.New)
	var permissionsView fyne.CanvasObject
	if permission.LocalNetworkNeeded {
		w.permissions = permissions.NewStatus(ctx, a, w.ShowDevices)
		permissionsView = w.permissions.View()
	}
	w.settings = settings.NewView(a, updates, permissionsView)
	w.body = container.NewStack()

	minSize := canvas.NewRectangle(color.Transparent)
	minSize.SetMinSize(fyne.NewSize(640, 480))
	w.SetContent(container.NewStack(minSize, container.NewBorder(top, nil, nil, nil, w.body)))

	// Fyne moves an item labelled exactly "Settings…" into the macOS app
	// menu, so the label isn't translated.
	settingsItem := fyne.NewMenuItem("Settings…", w.ShowSettings)
	settingsItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyComma, Modifier: fyne.KeyModifierShortcutDefault}
	w.Canvas().AddShortcut(settingsItem.Shortcut, func(fyne.Shortcut) { w.ShowSettings() })
	w.backItem = fyne.NewMenuItem(lang.L("Back"), w.goBack)
	w.backItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyLeftBracket, Modifier: fyne.KeyModifierShortcutDefault}
	w.Canvas().AddShortcut(w.backItem.Shortcut, func(fyne.Shortcut) { w.goBack() })
	// Esc only reaches the canvas while no widget has focus.
	w.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) {
		if e.Name == fyne.KeyEscape {
			w.goBack()
		}
	})
	w.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu(lang.L("File"), settingsItem),
		fyne.NewMenu(lang.L("View"), w.backItem),
	))
	w.ShowHome()
	w.SetMaster()
	w.Resize(fyne.NewSize(960, 640))
	return w
}

// ShowSettings shows the Settings view.
func (w *Window) ShowSettings() {
	w.show(w.settings, lang.L("Settings"), w.ShowHome)
	if w.permissions != nil {
		w.permissions.Refresh()
	}
}

// ShowReleaseNotes shows the release notes. It builds them again each time,
// so they include an update found since.
func (w *Window) ShowReleaseNotes() {
	w.show(settings.NewReleaseNotes(w.app.Metadata().Version, w.releases, w.updates), lang.L("Release notes"), w.ShowSettings)
}

// ShowDevices shows the devices. It checks for local network access, which
// starts the search once the app has it, until another view shows.
func (w *Window) ShowDevices() {
	w.show(w.devices.View(), lang.L("Devices"), w.ShowHome)
	w.devices.Shown()
	w.hide = w.devices.Hidden
}

// setDevice shows the active device's name and connection state on the
// devices button, or only its icon while name is empty.
func (w *Window) setDevice(name string, state mpc.State) {
	if name == "" {
		w.devicesButton.Clear()
	} else {
		w.devicesButton.Set(name, state)
	}
	w.bar.Refresh()
}

// ShowHome shows the home view.
func (w *Window) ShowHome() {
	w.show(w.devices.View(), "", nil)
	w.devices.HomeShown()
	w.hide = w.devices.Hidden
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

// show shows view, named name in the top bar. back leaves it, and is nil for
// the home view, which shows the wordmark instead.
func (w *Window) show(view fyne.CanvasObject, name string, back func()) {
	if w.hide != nil {
		w.hide()
		w.hide = nil
	}
	w.body.Objects = []fyne.CanvasObject{view}
	w.body.Refresh()
	w.titleName.SetText(name)
	if back == nil {
		w.title.Hide()
		w.wordmark.Show()
	} else {
		w.wordmark.Hide()
		w.title.Show()
	}
	w.bar.Refresh()
	w.back = back
	w.backItem.Disabled = back == nil
	w.MainMenu().Refresh()
}

// goBack leaves the view shown, unless it's the home view.
func (w *Window) goBack() {
	if w.back != nil {
		w.back()
	}
}
