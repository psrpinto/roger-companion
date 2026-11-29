// Package devices is the Devices screen: the MPCs the user paired, one of
// them active, and the others found on the network, to pair. Pairing guides
// the user on the device's card until the app can log in to it, then
// remembers it; nothing changes on it. The app stays connected to the active
// device.
package devices

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/mpc"
	"github.com/psrpinto/roger-companion/internal/permission"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// cardWidth is the width of a device's card, which sets the column's.
const cardWidth = 420

const (
	// pairedKey holds the paired devices as JSON. Their names and hosts are
	// kept so they're listed while they're off.
	pairedKey = "devices.paired"
	// activeKey holds the active device's ID, or nothing.
	activeKey = "devices.active"
)

var (
	// connect keeps the app logged in to an MPC. Tests replace it.
	connect = mpc.Connect
	// do runs a pairing's or the connection's update on the UI goroutine.
	// Tests replace it to run updates on theirs.
	do = fyne.Do
)

// Screen lists the paired MPCs and the others it finds on the network, once
// the app may reach it, and keeps the app connected to the active one.
type Screen struct {
	ctx   context.Context
	app   fyne.App
	prefs fyne.Preferences
	// stop ends the current visit's checks, search and pairings, or is nil
	// while the screen isn't shown.
	stop context.CancelFunc
	// visit lasts while the screen shows, and pairings with it.
	visit context.Context
	// searching is the visit the search runs for.
	searching context.Context
	// gate shows content once the app may reach the local network, and until
	// then the steps to allow it.
	gate    *permissions.Gate
	content fyne.CanvasObject
	// onStatus is told the active device's name and connection state, or
	// an empty name while none is active.
	onStatus func(name string, state mpc.State)

	// The rest is only used on the UI goroutine.
	found []discovery.Device
	// paired is in the order the devices were paired.
	paired []discovery.Device
	active string
	// pairings are the devices being paired, by ID.
	pairings map[string]*pairing
	// checkEvery is how often pairing checks a device.
	checkEvery time.Duration
	conn       connection
	// status says what the search is doing while it lists no other devices.
	status               *widget.Label
	pairedBox, othersBox *fyne.Container
}

// connection is the app's connection to the active device.
type connection struct {
	// host is where the device was when the connection started.
	host string
	// stop ends it, or is nil while no device is active.
	stop  context.CancelFunc
	state mpc.State
	err   error
}

// New returns the screen, and connects to the active device, if any.
// onStatus is told each change to the active device or its connection. The
// connection, searches and pairings stop when ctx is done.
func New(ctx context.Context, a fyne.App, onStatus func(name string, state mpc.State)) *Screen {
	s := &Screen{
		ctx:        ctx,
		app:        a,
		prefs:      a.Preferences(),
		onStatus:   onStatus,
		pairings:   map[string]*pairing{},
		checkEvery: checkInterval,
		status:     widget.NewLabel(lang.L("Looking for MPCs…")),
		pairedBox:  container.New(layout.NewCustomPaddedVBoxLayout(2 * theme.Padding())),
		othersBox:  container.New(layout.NewCustomPaddedVBoxLayout(2 * theme.Padding())),
	}
	if data := s.prefs.String(pairedKey); data != "" {
		if err := json.Unmarshal([]byte(data), &s.paired); err != nil {
			fyne.LogError("failed to read the paired devices", err)
		}
	}
	s.active = s.prefs.String(activeKey)
	// "Other" is a plural form to the translation files, so it has an ID.
	body := container.NewVBox(heading(lang.L("Paired")), s.pairedBox, heading(lang.X("devices.other", "Other")), s.othersBox)
	// A column as wide as a card.
	width := canvas.NewRectangle(color.Transparent)
	width.SetMinSize(fyne.NewSize(cardWidth, 0))
	column := container.NewStack(width, body)
	s.content = container.NewVScroll(container.NewPadded(container.NewHBox(layout.NewSpacer(), column, layout.NewSpacer())))
	s.gate = permissions.NewGate(a, s.content, s.startSearch)
	s.connectActive()
	s.render()
	return s
}

// View returns the screen's view.
func (s *Screen) View() fyne.CanvasObject {
	return s.gate.View()
}

// Shown checks for local network access, which starts the search once the
// app has it. Call it when the screen is shown: until then, nothing reaches
// the network.
func (s *Screen) Shown() {
	s.Hidden()
	ctx, stop := context.WithCancel(s.ctx)
	s.stop, s.visit = stop, ctx
	s.gate.Start(ctx)
}

// Hidden stops the search, the checks and any pairing. Call it when the
// screen is left. The devices found stay listed.
func (s *Screen) Hidden() {
	if s.stop != nil {
		s.stop()
	}
	s.stop, s.visit = nil, nil
	if len(s.pairings) > 0 {
		for id, p := range s.pairings {
			p.cancel()
			delete(s.pairings, id)
		}
		s.render()
	}
}

// startSearch looks for MPCs until ctx is done, unless it already does.
func (s *Screen) startSearch(ctx context.Context) {
	if s.searching == ctx {
		return
	}
	s.searching = ctx
	go discovery.Browse(ctx, func(devices []discovery.Device, err error) {
		fyne.Do(func() {
			// Once the screen is left, a late result changes nothing.
			if ctx.Err() == nil {
				s.update(devices, err)
			}
		})
	})
}

func (s *Screen) update(devices []discovery.Device, err error) {
	// Devices found on earlier visits stay listed.
	for _, d := range devices {
		if i := indexOf(s.found, d.ID); i >= 0 {
			s.found[i] = d
		} else {
			s.found = append(s.found, d)
		}
	}
	slices.SortFunc(s.found, func(a, b discovery.Device) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID))
	})
	// A paired device may advertise a new name, or move to a new host.
	changed := false
	for i, p := range s.paired {
		if j := indexOf(devices, p.ID); j >= 0 && devices[j] != p {
			s.paired[i] = devices[j]
			changed = true
		}
	}
	if changed {
		s.save()
		if i := indexOf(s.paired, s.active); i >= 0 && s.paired[i].Host != s.conn.host {
			s.connectActive()
		} else {
			s.notify()
		}
	}
	switch {
	case permission.IsDenied(err):
		s.gate.Denied()
	case err != nil:
		s.status.SetText(lang.L("Couldn't search the network: {{.Error}}", map[string]any{"Error": err}))
	default:
		s.status.SetText(lang.L("Looking for MPCs…"))
	}
	s.render()
}

// startPairing pairs d once the app can log in to it, until it's cancelled or
// the screen is left.
func (s *Screen) startPairing(d discovery.Device) {
	if s.visit == nil || s.pairings[d.ID] != nil {
		return
	}
	s.pairings[d.ID] = startPairing(s.visit, d, s.checkEvery, s.checked)
	s.render()
}

// cancelPairing stops pairing the device id.
func (s *Screen) cancelPairing(id string) {
	if p := s.pairings[id]; p != nil {
		p.cancel()
		delete(s.pairings, id)
		s.render()
	}
}

// checked applies the result of a pairing's check: it pairs the device once
// the app could log in to it.
func (s *Screen) checked(p *pairing, err error) {
	if s.pairings[p.device.ID] != p {
		return
	}
	if err == nil {
		p.cancel()
		delete(s.pairings, p.device.ID)
		s.pair(p.device)
		return
	}
	p.update(err)
	s.render()
}

// pair remembers d. The first device paired becomes the active one.
func (s *Screen) pair(d discovery.Device) {
	if indexOf(s.paired, d.ID) >= 0 {
		return
	}
	s.paired = append(s.paired, d)
	if s.active == "" {
		s.active = d.ID
		s.connectActive()
	}
	s.save()
	s.render()
}

// forget forgets the device id. If it was active, none is.
func (s *Screen) forget(id string) {
	s.paired = slices.DeleteFunc(s.paired, func(d discovery.Device) bool { return d.ID == id })
	if s.active == id {
		s.active = ""
		s.connectActive()
	}
	s.save()
	s.render()
}

// activate makes the paired device id the active one.
func (s *Screen) activate(id string) {
	s.active = id
	s.connectActive()
	s.save()
	s.render()
}

// connectActive closes the connection to the device that was active, if
// any, and connects to the active one.
func (s *Screen) connectActive() {
	if s.conn.stop != nil {
		s.conn.stop()
	}
	s.conn = connection{}
	if i := indexOf(s.paired, s.active); i >= 0 {
		host := s.paired[i].Host
		ctx, stop := context.WithCancel(s.ctx)
		s.conn = connection{host: host, stop: stop, state: mpc.Connecting}
		go connect(ctx, host, func(state mpc.State, err error) {
			do(func() {
				// Done means another device is active now.
				if ctx.Err() == nil {
					s.conn.state, s.conn.err = state, err
					s.render()
					s.notify()
				}
			})
		})
	}
	s.notify()
}

// notify tells onStatus the active device's name and connection state.
func (s *Screen) notify() {
	if s.onStatus == nil {
		return
	}
	if i := indexOf(s.paired, s.active); i >= 0 {
		s.onStatus(s.paired[i].Name, s.conn.state)
	} else {
		s.onStatus("", mpc.Disconnected)
	}
}

func (s *Screen) save() {
	data, err := json.Marshal(s.paired)
	if err != nil {
		fyne.LogError("failed to save the paired devices", err)
		return
	}
	s.prefs.SetString(pairedKey, string(data))
	s.prefs.SetString(activeKey, s.active)
}

// others returns the devices found that aren't paired, sorted by name.
func (s *Screen) others() []discovery.Device {
	return slices.DeleteFunc(slices.Clone(s.found), func(d discovery.Device) bool {
		return indexOf(s.paired, d.ID) >= 0
	})
}

// render lists the paired devices and the others.
func (s *Screen) render() {
	var paired []fyne.CanvasObject
	for _, d := range s.paired {
		paired = append(paired, s.pairedCard(d))
	}
	none := widget.NewLabel(lang.L("No devices paired yet. Pair one below."))
	none.Importance = widget.LowImportance
	showCards(s.pairedBox, paired, none)

	var others []fyne.CanvasObject
	for _, d := range s.others() {
		others = append(others, s.otherCard(d))
	}
	showCards(s.othersBox, others, s.status)
	// Wrapped text, as in pairing's steps, only knows its height once it's
	// laid out at the card's width, so the cards are laid out again.
	s.content.Refresh()
}

// otherCard shows a device that isn't paired: Pair, or how pairing goes.
func (s *Screen) otherCard(d discovery.Device) fyne.CanvasObject {
	p := s.pairings[d.ID]
	if p == nil {
		pair := widget.NewButton(lang.L("Pair"), func() { s.startPairing(d) })
		return deviceCard(d, nil, nil, container.NewBorder(nil, nil, nil, pair))
	}
	status := container.NewHBox(p.activity, widget.NewLabel(lang.L("Pairing…")))
	cancel := widget.NewButton(lang.L("Cancel"), func() { s.cancelPairing(d.ID) })
	return deviceCard(d, status, p.steps(s.app.Metadata().Name), container.NewBorder(nil, nil, nil, cancel))
}

// showCards shows cards in box, one above the other, or empty if there are
// none.
func showCards(box *fyne.Container, cards []fyne.CanvasObject, empty fyne.CanvasObject) {
	if len(cards) == 0 {
		cards = []fyne.CanvasObject{empty}
	}
	box.Objects = cards
	box.Refresh()
}

// pairedCard shows a paired device: whether it's active, and if it is,
// whether the app is connected to it.
func (s *Screen) pairedCard(d discovery.Device) fyne.CanvasObject {
	forget := widget.NewButton(lang.L("Forget"), func() { s.forget(d.ID) })
	if d.ID != s.active {
		status := faded(lang.L("Paired"))
		activate := widget.NewButton(lang.L("Make active"), func() { s.activate(d.ID) })
		return deviceCard(d, status, nil, container.NewBorder(nil, nil, nil, forget, container.NewHBox(activate)))
	}
	label := widget.NewLabel(connectionText(s.conn.state, s.conn.err))
	label.Truncation = fyne.TextTruncateEllipsis
	if s.conn.state == mpc.Connected {
		label.Importance = widget.SuccessImportance
	} else {
		label.Importance = widget.LowImportance
	}
	return deviceCard(d, label, nil, container.NewBorder(nil, nil, nil, forget))
}

// connectionText says what state the connection to the active device is in,
// and why it isn't connected.
func connectionText(state mpc.State, err error) string {
	switch state {
	case mpc.Connected:
		return lang.L("Connected")
	case mpc.Connecting:
		return lang.L("Connecting…")
	}
	var reason string
	switch {
	case errors.Is(err, mpc.ErrSSHOff):
		reason = lang.L("the Developer Panel is off")
	case errors.Is(err, mpc.ErrNeedsKey):
		reason = lang.L("it only accepts SSH keys")
	default:
		reason = lang.L("not reachable")
	}
	return lang.L("Not connected: {{.Reason}}", map[string]any{"Reason": reason})
}

// deviceCard shows d's name, serial and host on a card, then its status and
// steps, if any, then actions.
func deviceCard(d discovery.Device, status fyne.CanvasObject, steps []fyne.CanvasObject, actions fyne.CanvasObject) fyne.CanvasObject {
	name := widget.NewLabelWithStyle(d.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	name.Truncation = fyne.TextTruncateEllipsis
	lines := []fyne.CanvasObject{name}
	if d.Serial != "" {
		lines = append(lines, faded(lang.L("Serial {{.Serial}}", map[string]any{"Serial": d.Serial})))
	}
	lines = append(lines, faded(d.Host))
	// Labels inset their text, buttons and activity indicators don't: the
	// padding lines them up with the text.
	inner := theme.InnerPadding()
	switch status.(type) {
	case nil:
	case *widget.Label:
		lines = append(lines, status)
	default:
		lines = append(lines, container.New(layout.NewCustomPaddedLayout(0, 0, inner, 0), status))
	}
	actions = container.New(layout.NewCustomPaddedLayout(0, inner, inner, inner), actions)
	// The lines overlap by their labels' padding, to read as one block.
	title := container.New(layout.NewCustomPaddedVBoxLayout(-inner), lines...)
	body := append([]fyne.CanvasObject{title}, steps...)
	return newCard(container.NewVBox(append(body, actions)...))
}

// faded is a line of secondary text that's cut short if it doesn't fit.
func faded(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Importance = widget.LowImportance
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

func heading(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

func indexOf(devices []discovery.Device, id string) int {
	return slices.IndexFunc(devices, func(d discovery.Device) bool { return d.ID == id })
}
