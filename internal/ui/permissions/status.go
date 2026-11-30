package permissions

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/permission"
)

// Status shows whether the app has its permissions, in Settings.
type Status struct {
	ctx   context.Context
	app   fyne.App
	state *widget.Label
	setUp *widget.Button
	view  fyne.CanvasObject
}

// NewStatus returns the permissions' status. setUp shows the steps to allow
// them. Checks stop when ctx is done.
func NewStatus(ctx context.Context, a fyne.App, setUp func()) *Status {
	s := &Status{ctx: ctx, app: a, state: widget.NewLabel(""), setUp: widget.NewButton(lang.L("Set up…"), setUp)}
	key := widget.NewLabelWithStyle(lang.L("Local network"), fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
	s.view = container.NewVBox(
		container.New(layout.NewFormLayout(), key, s.state),
		container.NewHBox(s.setUp),
	)
	return s
}

// View returns the status's view.
func (s *Status) View() fyne.CanvasObject {
	return s.view
}

// Refresh checks the permissions again. Until the user has asked for local
// network access, it doesn't check: that would raise the system's alert.
func (s *Status) Refresh() {
	if !s.app.Preferences().Bool(requestedKey) {
		s.show(lang.L("Not set up"), true)
		return
	}
	s.state.Importance = widget.MediumImportance
	s.state.SetText(lang.L("Checking…"))
	go func() {
		ok, err := permission.CheckLocalNetwork(s.ctx)
		fyne.Do(func() {
			switch {
			case err != nil:
				fyne.LogError("failed to check for local network access", err)
				s.show(lang.L("Couldn't reach the local network. Make sure this device is connected to a network."), false)
			case ok:
				s.show(lang.L("Allowed"), false)
				s.state.Importance = widget.SuccessImportance
				s.state.Refresh()
			default:
				s.show(lang.L("Not allowed"), true)
			}
		})
	}()
}

// show shows state, and the Set up button if setUp is true.
func (s *Status) show(state string, setUp bool) {
	s.state.Importance = widget.MediumImportance
	s.state.SetText(state)
	if setUp {
		s.setUp.Show()
	} else {
		s.setUp.Hide()
	}
}
