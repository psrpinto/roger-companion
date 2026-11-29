// Package permissions is the wizard that asks for the system permissions the
// app needs, and the permissions' status in Settings.
package permissions

import (
	"image/color"
	"net/url"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/permission"
)

// Preference keys.
const (
	// doneKey is set once the user has finished or skipped the wizard.
	doneKey = "permissions.done"
	// requestedKey is set once the user has asked for local network access.
	// Until then nothing may check it, since checking raises the alert.
	requestedKey = "permissions.localNetwork.requested"
)

const (
	// pollInterval is how often the wizard checks for access while it waits.
	pollInterval = time.Second
	// hintAfter is how many checks without access pass before the wizard
	// explains how to allow it in System Settings.
	hintAfter = 5
)

// Needed reports whether the wizard should show when the app opens: the
// system asks for a permission and the user hasn't been through the wizard.
func Needed(a fyne.App) bool {
	return permission.LocalNetworkNeeded && !a.Preferences().Bool(doneKey)
}

// Wizard guides the user through granting the app's permissions.
type Wizard struct {
	app  fyne.App
	done func()
	body *fyne.Container

	// stop ends the checks for access. It's closed once, by Stop.
	stop     chan struct{}
	stopOnce sync.Once
}

// NewWizard returns the wizard. done is called when the user finishes or
// skips it.
func NewWizard(a fyne.App, done func()) *Wizard {
	w := &Wizard{app: a, done: done, body: container.NewStack(), stop: make(chan struct{})}
	w.showIntro()
	return w
}

// View returns the wizard's view.
func (w *Wizard) View() fyne.CanvasObject {
	return w.body
}

// Stop ends the checks for access. Call it when the wizard is no longer shown.
func (w *Wizard) Stop() {
	w.stopOnce.Do(func() { close(w.stop) })
}

func (w *Wizard) showIntro() {
	name := w.app.Metadata().Name
	notNow := widget.NewButton(lang.L("Not now"), w.finish)
	cont := widget.NewButton(lang.L("Continue"), w.request)
	cont.Importance = widget.HighImportance
	w.showStep(
		lang.L("Allow local network access"),
		[]fyne.CanvasObject{paragraph(lang.L("{{.App}} finds your MPC on the local network. macOS asks whether to allow that.", map[string]string{"App": name}))},
		notNow, cont,
	)
}

// request asks for local network access and waits for it.
func (w *Wizard) request() {
	w.app.Preferences().SetBool(requestedKey, true)
	permission.RequestLocalNetwork()

	name := w.app.Metadata().Name
	waiting := paragraph(lang.L("Choose Allow in the dialog macOS shows."))
	hint := paragraph(lang.L("If you chose Don't Allow, turn on {{.App}} in System Settings › Privacy & Security › Local Network.", map[string]string{"App": name}))
	openSettings := widget.NewButton(lang.L("Open System Settings"), func() {
		if u, err := url.Parse(permission.LocalNetworkSettingsURL); err == nil {
			if err := w.app.OpenURL(u); err != nil {
				fyne.LogError("failed to open System Settings", err)
			}
		}
	})
	problem := paragraph("")
	hint.Hide()
	openSettings.Hide()
	problem.Hide()
	w.showStep(
		lang.L("Allow local network access"),
		[]fyne.CanvasObject{waiting, hint, container.NewHBox(openSettings), problem},
		widget.NewButton(lang.L("Not now"), w.finish), nil,
	)

	go w.poll(func(checks int, err error) {
		if err != nil {
			problem.SetText(lang.L("Couldn't reach the local network: {{.Error}}", map[string]any{"Error": err}))
			problem.Show()
			return
		}
		problem.Hide()
		if checks >= hintAfter {
			hint.Show()
			openSettings.Show()
		}
	})
}

// poll checks for access until the app has it or the wizard stops. It shows
// the last step once the app has access, and otherwise calls waiting with
// the number of checks so far and the last check's error.
func (w *Wizard) poll(waiting func(checks int, err error)) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for checks := 1; ; checks++ {
		ok, err := permission.CheckLocalNetwork()
		if ok {
			fyne.Do(w.showDone)
			return
		}
		fyne.Do(func() { waiting(checks, err) })
		select {
		case <-w.stop:
			return
		case <-ticker.C:
		}
	}
}

func (w *Wizard) showDone() {
	select {
	case <-w.stop:
		return
	default:
	}
	finish := widget.NewButton(lang.L("Done"), w.finish)
	finish.Importance = widget.HighImportance
	w.showStep(
		lang.L("Local network access is on"),
		[]fyne.CanvasObject{paragraph(lang.L("{{.App}} can now find devices on your network.", map[string]string{"App": w.app.Metadata().Name}))},
		nil, finish,
	)
}

// finish leaves the wizard, which won't show again when the app opens.
func (w *Wizard) finish() {
	w.Stop()
	w.app.Preferences().SetBool(doneKey, true)
	w.done()
}

// showStep shows a step: a heading, its content and, at the bottom, a
// secondary and a primary button (either may be nil).
func (w *Wizard) showStep(heading string, content []fyne.CanvasObject, secondary, primary *widget.Button) {
	title := widget.NewLabelWithStyle(heading, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameSubHeadingText
	buttons := container.NewHBox(layout.NewSpacer())
	for _, b := range []*widget.Button{secondary, primary} {
		if b != nil {
			buttons.Add(b)
		}
	}
	// A fixed width, so the text wraps instead of stretching across the window.
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(440, 0))
	column := container.NewVBox(append(append([]fyne.CanvasObject{title}, content...), widget.NewSeparator(), buttons)...)
	w.body.Objects = []fyne.CanvasObject{container.NewCenter(container.NewStack(width, column))}
	w.body.Refresh()
}

func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
