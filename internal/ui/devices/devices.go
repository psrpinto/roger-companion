// Package devices is the Devices screen: the MPCs the user paired, one of
// them active, and the others found on the network, to pair. Pairing guides
// the user until the app can log in to a device, then remembers it; nothing
// changes on it.
package devices

import (
	"cmp"
	"context"
	"encoding/json"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/permission"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// cardWidth is the width of a device's card, which sets the column's.
const cardWidth = 360

const (
	// pairedKey holds the paired devices as JSON. Their names and hosts are
	// kept so they're listed while they're off.
	pairedKey = "devices.paired"
	// activeKey holds the active device's ID, or nothing.
	activeKey = "devices.active"
)

// Screen lists the paired MPCs and the others it finds on the network, once
// the app may reach it.
type Screen struct {
	ctx   context.Context
	prefs fyne.Preferences
	// stop ends the current visit's checks and search, or is nil while the
	// screen isn't shown.
	stop context.CancelFunc
	// searching is the visit the search runs for.
	searching context.Context
	// gate shows content once the app may reach the local network, and until
	// then the steps to allow it.
	gate    *permissions.Gate
	content fyne.CanvasObject
	// onPair pairs a device found.
	onPair func(discovery.Device)

	// The rest is only used on the UI goroutine.
	found []discovery.Device
	// paired is in the order the devices were paired.
	paired []discovery.Device
	active string
	// status says what the search is doing while it lists no other devices.
	status               *widget.Label
	pairedBox, othersBox *fyne.Container
}

// New returns the screen. Its Pair buttons call onPair, which pairs the device
// with Pair once the app can log in to it. Searches stop when ctx is done.
func New(ctx context.Context, a fyne.App, onPair func(discovery.Device)) *Screen {
	s := &Screen{
		ctx:       ctx,
		prefs:     a.Preferences(),
		onPair:    onPair,
		status:    widget.NewLabel(lang.L("Looking for MPCs…")),
		pairedBox: container.New(layout.NewCustomPaddedVBoxLayout(2 * theme.Padding())),
		othersBox: container.New(layout.NewCustomPaddedVBoxLayout(2 * theme.Padding())),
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
	s.stop = stop
	s.gate.Start(ctx)
}

// Hidden stops the search and the checks. Call it when the screen is left.
// The devices found stay listed.
func (s *Screen) Hidden() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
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

// Pair remembers d. The first device paired becomes the active one.
func (s *Screen) Pair(d discovery.Device) {
	if indexOf(s.paired, d.ID) >= 0 {
		return
	}
	s.paired = append(s.paired, d)
	if s.active == "" {
		s.active = d.ID
	}
	s.save()
	s.render()
}

// forget forgets the device id. If it was active, none is.
func (s *Screen) forget(id string) {
	s.paired = slices.DeleteFunc(s.paired, func(d discovery.Device) bool { return d.ID == id })
	if s.active == id {
		s.active = ""
	}
	s.save()
	s.render()
}

// activate makes the paired device id the active one.
func (s *Screen) activate(id string) {
	s.active = id
	s.save()
	s.render()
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
		pair := widget.NewButton(lang.L("Pair"), func() { s.onPair(d) })
		others = append(others, deviceCard(d, container.NewBorder(nil, nil, nil, pair)))
	}
	showCards(s.othersBox, others, s.status)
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

func (s *Screen) pairedCard(d discovery.Device) fyne.CanvasObject {
	var state fyne.CanvasObject
	if d.ID == s.active {
		label := widget.NewLabel(lang.L("Active"))
		label.Importance = widget.SuccessImportance
		state = container.NewHBox(widget.NewIcon(theme.NewSuccessThemedResource(theme.ConfirmIcon())), label)
	} else {
		state = widget.NewButton(lang.L("Make active"), func() { s.activate(d.ID) })
	}
	forget := widget.NewButton(lang.L("Forget"), func() { s.forget(d.ID) })
	return deviceCard(d, container.NewBorder(nil, nil, nil, forget, container.NewHBox(state)))
}

// deviceCard shows d's name, serial and host on a card, with actions under
// them.
func deviceCard(d discovery.Device, actions fyne.CanvasObject) fyne.CanvasObject {
	name := widget.NewLabelWithStyle(d.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	name.Truncation = fyne.TextTruncateEllipsis
	lines := []fyne.CanvasObject{name}
	if d.Serial != "" {
		lines = append(lines, faded(lang.L("Serial {{.Serial}}", map[string]any{"Serial": d.Serial})))
	}
	lines = append(lines, faded(d.Host))
	// Labels inset their text, buttons don't: the padding lines the buttons
	// up with the text.
	inner := theme.InnerPadding()
	actions = container.New(layout.NewCustomPaddedLayout(0, inner, inner, inner), actions)
	// The lines overlap by their labels' padding, to read as one block.
	title := container.New(layout.NewCustomPaddedVBoxLayout(-inner), lines...)
	return newCard(container.NewVBox(title, actions))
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
