// Package permissions guides the user through allowing what the app needs
// from the system, and shows the permissions' status in Settings.
package permissions

import (
	"context"
	"image/color"
	"net/url"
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

// requestedKey is set once the user has asked for local network access.
// The system can't be asked whether the app has access: only trying tells,
// and trying before the user asked would raise the system's alert unasked.
const requestedKey = "permissions.localNetwork.requested"

// pollInterval is how often the gate checks for access while it waits.
const pollInterval = time.Second

// Gate shows content once the app may reach the local network, and until
// then the steps to allow it.
type Gate struct {
	ctx       context.Context
	app       fyne.App
	content   fyne.CanvasObject
	onAllowed func()
	body      *fyne.Container

	// The rest is only used on the UI goroutine.
	showingContent bool
	polling        bool
	// problem shows why the last check failed, on the waiting step.
	problem *widget.Label
}

// NewGate returns a gate in front of content. onAllowed is called each time
// content shows because the app has access. Checks stop when ctx is done.
func NewGate(ctx context.Context, a fyne.App, content fyne.CanvasObject, onAllowed func()) *Gate {
	return &Gate{ctx: ctx, app: a, content: content, onAllowed: onAllowed, body: container.NewStack()}
}

// View returns the gate's view.
func (g *Gate) View() fyne.CanvasObject {
	return g.body
}

// Start shows content if the app has access, and otherwise the first step
// that applies.
func (g *Gate) Start() {
	switch {
	case !permission.LocalNetworkNeeded:
		g.allow()
	case !g.app.Preferences().Bool(requestedKey):
		g.showIntro()
	default:
		go func() {
			ok, err := permission.CheckLocalNetwork(g.ctx)
			fyne.Do(func() {
				// An error other than a refusal says nothing about access, so
				// content shows, with its own errors.
				if ok || err != nil {
					g.allow()
				} else {
					g.wait(false)
				}
			})
		}()
	}
}

// Denied shows the steps again after the system refused content's access.
func (g *Gate) Denied() {
	if g.showingContent {
		g.wait(false)
	}
}

func (g *Gate) allow() {
	g.showingContent = true
	g.body.Objects = []fyne.CanvasObject{g.content}
	g.body.Refresh()
	g.onAllowed()
}

func (g *Gate) showIntro() {
	cont := widget.NewButton(lang.L("Continue"), g.request)
	cont.Importance = widget.HighImportance
	g.showStep(
		paragraph(lang.L("To connect to your MPC, {{.App}} needs access to your local network. macOS will ask you to allow it.", map[string]string{"App": g.app.Metadata().Name})),
		container.NewHBox(layout.NewSpacer(), cont),
	)
}

// request asks for local network access, which the first check does, and
// waits for it.
func (g *Gate) request() {
	g.app.Preferences().SetBool(requestedKey, true)
	g.wait(true)
}

// wait shows the step that waits for access, and checks until the app has
// it. asked is true right after the user clicked Continue. The app can't tell
// whether macOS is asking then, or answered before (it asks only once), so
// the step covers both. Otherwise access was already refused.
func (g *Gate) wait(asked bool) {
	g.showingContent = false
	name := map[string]string{"App": g.app.Metadata().Name}
	text := lang.L("{{.App}} doesn't have access to your local network. Turn it on in System Settings › Privacy & Security › Local Network.", name)
	if asked {
		text = lang.L("Choose Allow if macOS asks. If it doesn't ask, or you chose Don't Allow, turn on {{.App}} in System Settings › Privacy & Security › Local Network.", name)
	}
	g.problem = paragraph("")
	g.problem.Hide()
	g.showStep(paragraph(text), container.NewHBox(widget.NewButton(lang.L("Open System Settings"), g.openSettings)), g.problem)
	if !g.polling {
		g.polling = true
		go g.poll()
	}
}

// poll checks for access until the app has it or ctx is done.
func (g *Gate) poll() {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		ok, err := permission.CheckLocalNetwork(g.ctx)
		fyne.Do(func() {
			if ok {
				g.polling = false
				g.allow()
			} else {
				g.showProblem(err)
			}
		})
		if ok {
			return
		}
		select {
		case <-g.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// showProblem shows err on the waiting step, or hides the last one if err is
// nil (the check was refused, as the step expects).
func (g *Gate) showProblem(err error) {
	if err == nil {
		g.problem.Hide()
		return
	}
	g.problem.SetText(lang.L("Couldn't reach the local network: {{.Error}}", map[string]any{"Error": err}))
	g.problem.Show()
}

func (g *Gate) openSettings() {
	u, err := url.Parse(permission.LocalNetworkSettingsURL)
	if err == nil {
		err = g.app.OpenURL(u)
	}
	if err != nil {
		fyne.LogError("failed to open System Settings", err)
	}
}

// showStep shows a step under the heading, at a width that suits reading.
func (g *Gate) showStep(content ...fyne.CanvasObject) {
	title := widget.NewLabelWithStyle(lang.L("Allow local network access"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameSubHeadingText
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(440, 0))
	column := container.NewVBox(append([]fyne.CanvasObject{title}, content...)...)
	g.body.Objects = []fyne.CanvasObject{container.NewCenter(container.NewStack(width, column))}
	g.body.Refresh()
}

func paragraph(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}
