package devices

import (
	"context"
	"errors"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/mpc"
)

// checkInterval is how often pairing checks the MPC while it waits for it.
const checkInterval = 2 * time.Second

// stage is what pairing waits for.
type stage int

const (
	// checking is the first check.
	checking stage = iota
	// developerPanel waits for the user to turn on the Developer Panel.
	developerPanel
	// keysOnly waits for SSH to accept the app without a key.
	keysOnly
)

// Pairing pairs a device once the app can log in to it, and until then shows
// what to set up on it.
type Pairing struct {
	ctx      context.Context
	app      fyne.App
	device   discovery.Device
	onPaired func(discovery.Device)
	check    func(ctx context.Context, host string) error
	body     *fyne.Container
	// stop ends the current visit's checks, or is nil while the view isn't
	// shown.
	stop context.CancelFunc

	// The rest is only used on the UI goroutine.
	stage stage
	// problem shows why the last check failed, if it wasn't for the reason
	// the step expects.
	problem *widget.Label
}

// NewPairing returns the view that pairs d. It calls onPaired once the app
// can log in to d. Checks stop when ctx is done.
func NewPairing(ctx context.Context, a fyne.App, d discovery.Device, onPaired func(discovery.Device)) *Pairing {
	p := &Pairing{ctx: ctx, app: a, device: d, onPaired: onPaired, check: mpc.CheckSSH, body: container.NewStack()}
	p.problem = paragraph("")
	p.problem.Importance = widget.LowImportance
	p.problem.Hide()
	p.show(checking)
	return p
}

// View returns the pairing view.
func (p *Pairing) View() fyne.CanvasObject {
	return p.body
}

// Shown checks the device until the app can log in to it. Call it when the
// view is shown.
func (p *Pairing) Shown() {
	p.Hidden()
	ctx, stop := context.WithCancel(p.ctx)
	p.stop = stop
	go p.poll(ctx)
}

// Hidden stops the checks. Call it when the view is left.
func (p *Pairing) Hidden() {
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
}

// poll checks the device until the app can log in to it or ctx is done.
func (p *Pairing) poll(ctx context.Context) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		err := p.check(ctx, p.device.Host)
		fyne.Do(func() {
			// Done means the view was left: pairing no longer happens.
			if ctx.Err() == nil {
				p.update(err)
			}
		})
		if err == nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// update applies a check's result.
func (p *Pairing) update(err error) {
	switch {
	case err == nil:
		p.Hidden()
		p.onPaired(p.device)
		return
	case errors.Is(err, mpc.ErrSSHOff):
		p.show(developerPanel)
	case errors.Is(err, mpc.ErrNeedsKey):
		p.show(keysOnly)
	default:
		p.problem.SetText(lang.L("Couldn't connect to {{.Name}}: {{.Error}}", map[string]any{"Name": p.device.Name, "Error": err}))
		p.problem.Show()
		return
	}
	p.problem.Hide()
}

// show shows the step for s, unless it already shows.
func (p *Pairing) show(s stage) {
	if s == p.stage && len(p.body.Objects) > 0 {
		return
	}
	p.stage = s
	names := map[string]string{"App": p.app.Metadata().Name, "Name": p.device.Name}
	var title string
	var text []fyne.CanvasObject
	switch s {
	case checking:
		title = lang.L("Pairing")
		text = []fyne.CanvasObject{paragraph(lang.L("Checking that {{.App}} can connect to {{.Name}}…", names))}
	case developerPanel:
		title = lang.L("Turn on the Developer Panel")
		note := paragraph(lang.L("With the Developer Panel on, anyone on your network can log in to your MPC."))
		note.Importance = widget.LowImportance
		text = []fyne.CanvasObject{
			paragraph(lang.L("{{.App}} connects to your MPC through its Developer Panel. On your MPC, open Menu › Preferences › Enhancements and turn on Developer Panel. {{.Name}} is paired as soon as {{.App}} can connect.", names)),
			note,
		}
	case keysOnly:
		title = lang.L("Can't connect")
		text = []fyne.CanvasObject{paragraph(lang.L("{{.Name}} only accepts SSH keys, which {{.App}} can't use yet.", names))}
	}
	p.body.Objects = []fyne.CanvasObject{newStep(title, append(text, p.problem)...)}
	p.body.Refresh()
}

// stepWidth is the width of a step's column, which suits reading.
const stepWidth = 440

// newStep shows content under the heading title, centred in a column.
func newStep(title string, content ...fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	heading.SizeName = theme.SizeNameSubHeadingText
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(stepWidth, 0))
	column := container.NewVBox(append([]fyne.CanvasObject{heading}, content...)...)
	return container.NewCenter(container.NewStack(width, column))
}

// paragraph is text that wraps at the step's width.
func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
