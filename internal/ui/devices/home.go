package devices

import (
	"errors"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/mpc"
)

// Home returns the home view. While the app isn't connected to the active
// device, or none is active, it says how to get connected. Once it's
// connected, the view is empty.
func (s *Screen) Home() fyne.CanvasObject {
	return s.home
}

// renderHome shows on the home view how to get connected, if the app isn't.
func (s *Screen) renderHome() {
	names := map[string]any{"App": s.app.Metadata().Name}
	if i := indexOf(s.paired, s.active); i >= 0 {
		names["Name"] = s.name(s.paired[i])
	}
	var lines []fyne.CanvasObject
	connecting := false
	switch {
	case len(s.paired) == 0:
		lines = []fyne.CanvasObject{
			heading(lang.L("Connect your MPC")),
			paragraph(lang.L("{{.App}} works with MPCs on the same network as this device. Pair yours from Devices.", names)),
		}
	case names["Name"] == nil:
		lines = []fyne.CanvasObject{
			heading(lang.L("Connect your MPC")),
			paragraph(lang.L("Make one of your paired MPCs active in Devices.")),
		}
	// Connected, or connecting for only a moment: nothing to say.
	case s.conn.state == mpc.Connected, s.conn.state == mpc.Connecting && !s.conn.slow:
	case s.conn.state == mpc.Connecting:
		connecting = true
		lines = []fyne.CanvasObject{container.NewCenter(container.NewHBox(s.homeActivity, widget.NewLabel(lang.L("Connecting to {{.Name}}…", names))))}
	case errors.Is(s.conn.err, mpc.ErrSSHOff):
		lines = append([]fyne.CanvasObject{heading(lang.L("Turn on the Developer Panel"))},
			developerPanelText(lang.L("{{.App}} connects to your MPC through its Developer Panel. On your MPC, open Menu › Preferences › Enhancements and turn on Developer Panel. {{.App}} will connect to {{.Name}} as soon as it can.", names))...)
	case errors.Is(s.conn.err, mpc.ErrNeedsKey):
		lines = []fyne.CanvasObject{
			heading(lang.L("Can't connect to {{.Name}}", names)),
			paragraph(lang.L("{{.Name}} only accepts SSH keys, which {{.App}} can't use yet.", names)),
		}
	default:
		lines = []fyne.CanvasObject{
			heading(lang.L("Can't reach {{.Name}}", names)),
			paragraph(lang.L("Make sure {{.Name}} is on and connected to the same network as this device. {{.App}} will connect as soon as it can.", names)),
		}
	}
	if connecting {
		s.homeActivity.Start()
	} else {
		s.homeActivity.Stop()
	}
	if len(lines) == 0 {
		s.home.Objects = nil
		s.home.Refresh()
		return
	}
	if !connecting {
		open := widget.NewButton(lang.L("Open Devices"), s.onOpen)
		open.Importance = widget.HighImportance
		// Labels inset their text, buttons don't: the padding lines it up.
		inset := layout.NewCustomPaddedLayout(theme.Padding(), 0, theme.InnerPadding(), 0)
		lines = append(lines, container.New(inset, container.NewHBox(open)))
	}
	// A column as wide as a card, in the middle of the view.
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(cardWidth, 0))
	s.home.Objects = []fyne.CanvasObject{container.NewCenter(container.NewStack(width, container.NewVBox(lines...)))}
	s.home.Refresh()
}
