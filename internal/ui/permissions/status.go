package permissions

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/permission"
)

// Status shows whether the app has its permissions, in Settings.
type Status struct {
	app   fyne.App
	state *widget.Label
	view  fyne.CanvasObject
}

// NewStatus returns the permissions' status. setUp opens the wizard.
func NewStatus(a fyne.App, setUp func()) *Status {
	s := &Status{app: a, state: widget.NewLabel("")}
	key := widget.NewLabelWithStyle(lang.L("Local network"), fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
	s.view = container.NewVBox(
		container.New(layout.NewFormLayout(), key, s.state),
		container.NewHBox(widget.NewButton(lang.L("Set up…"), setUp)),
	)
	return s
}

// View returns the status's view.
func (s *Status) View() fyne.CanvasObject {
	return s.view
}

// Refresh checks the permissions again. Until the user has asked for local
// network access in the wizard, it doesn't check: that would raise the
// system's alert.
func (s *Status) Refresh() {
	if !s.app.Preferences().Bool(requestedKey) {
		s.state.SetText(lang.L("Not set up"))
		return
	}
	s.state.SetText(lang.L("Checking…"))
	go func() {
		ok, err := permission.CheckLocalNetwork()
		fyne.Do(func() {
			switch {
			case err != nil:
				s.state.SetText(lang.L("Couldn't reach the local network: {{.Error}}", map[string]any{"Error": err}))
			case ok:
				s.state.SetText(lang.L("Allowed"))
			default:
				s.state.SetText(lang.L("Not allowed"))
			}
		})
	}()
}
