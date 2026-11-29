// Package devices is the Devices screen: the MPCs the user paired, one of
// them active, and the others found on the network, to pair. Pairing only
// remembers a device; nothing changes on it.
package devices

import (
	"context"
	"encoding/json"
	"slices"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/permission"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

const (
	// pairedKey holds the paired devices as JSON. Their names and hosts are
	// kept so they're listed while they're off.
	pairedKey = "devices.paired"
	// activeKey holds the active device's ID, or nothing.
	activeKey = "devices.active"
)

// Screen lists the paired MPCs, and the others it finds on the network once
// the app may reach it.
type Screen struct {
	ctx    context.Context
	prefs  fyne.Preferences
	start  sync.Once
	search sync.Once
	// gate shows the other devices once the app may reach the local network,
	// and until then the steps to allow it. The paired ones need no access.
	gate *permissions.Gate

	// The rest is only used on the UI goroutine.
	found []discovery.Device
	// paired is in the order the devices were paired.
	paired []discovery.Device
	active string
	// status says what the search is doing while it lists no other devices.
	status               *widget.Label
	pairedBox, othersBox *fyne.Container
	view                 fyne.CanvasObject
}

// New returns the screen. Searches stop when ctx is done.
func New(ctx context.Context, a fyne.App) *Screen {
	s := &Screen{
		ctx:       ctx,
		prefs:     a.Preferences(),
		status:    widget.NewLabel(lang.L("Looking for MPCs…")),
		pairedBox: container.NewVBox(),
		othersBox: container.NewVBox(),
	}
	s.gate = permissions.NewGate(ctx, a, s.othersBox, s.startSearch)
	if data := s.prefs.String(pairedKey); data != "" {
		if err := json.Unmarshal([]byte(data), &s.paired); err != nil {
			fyne.LogError("failed to read the paired devices", err)
		}
	}
	s.active = s.prefs.String(activeKey)
	body := container.NewVBox(heading(lang.L("My devices")), s.pairedBox, heading(lang.L("Other devices")), s.gate.View())
	s.view = container.NewVScroll(container.NewPadded(body))
	s.render()
	return s
}

// View returns the screen's view.
func (s *Screen) View() fyne.CanvasObject {
	return s.view
}

// Start checks for local network access, which starts the search once the app
// has it, unless it already has. Until then, nothing reaches the network.
func (s *Screen) Start() {
	s.start.Do(s.gate.Start)
}

// startSearch starts looking for MPCs, unless it already has.
func (s *Screen) startSearch() {
	s.search.Do(func() {
		go discovery.Browse(s.ctx, func(devices []discovery.Device, err error) {
			fyne.Do(func() { s.update(devices, err) })
		})
	})
}

func (s *Screen) update(devices []discovery.Device, err error) {
	s.found = devices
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

// pair remembers d. The first device paired becomes the active one.
func (s *Screen) pair(d discovery.Device) {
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

// others returns the devices found that aren't paired, sorted as discovery
// sorts them.
func (s *Screen) others() []discovery.Device {
	return slices.DeleteFunc(slices.Clone(s.found), func(d discovery.Device) bool {
		return indexOf(s.paired, d.ID) >= 0
	})
}

// render lists the paired devices and the others.
func (s *Screen) render() {
	var paired []fyne.CanvasObject
	for _, d := range s.paired {
		paired = append(paired, s.pairedRow(d))
	}
	if len(s.paired) == 0 {
		none := widget.NewLabel(lang.L("No devices paired yet. Pair one from Other devices."))
		none.Importance = widget.LowImportance
		paired = append(paired, none)
	}
	s.pairedBox.Objects = paired
	s.pairedBox.Refresh()

	var others []fyne.CanvasObject
	for _, d := range s.others() {
		pair := widget.NewButton(lang.L("Pair"), func() { s.pair(d) })
		others = append(others, row(d, pair))
	}
	if len(others) == 0 {
		others = append(others, s.status)
	}
	s.othersBox.Objects = others
	s.othersBox.Refresh()
}

func (s *Screen) pairedRow(d discovery.Device) fyne.CanvasObject {
	var state fyne.CanvasObject
	if d.ID == s.active {
		label := widget.NewLabel(lang.L("Active"))
		label.Importance = widget.HighImportance
		state = container.NewHBox(widget.NewIcon(theme.NewPrimaryThemedResource(theme.ConfirmIcon())), label)
	} else {
		state = widget.NewButton(lang.L("Make active"), func() { s.activate(d.ID) })
	}
	var more *widget.Button
	more = widget.NewButtonWithIcon("", theme.MoreVerticalIcon(), func() {
		menu := fyne.NewMenu("", fyne.NewMenuItem(lang.L("Forget"), func() { s.forget(d.ID) }))
		c := fyne.CurrentApp().Driver().CanvasForObject(more)
		widget.ShowPopUpMenuAtRelativePosition(menu, c, fyne.NewPos(0, more.Size().Height), more)
	})
	more.Importance = widget.LowImportance
	return row(d, container.NewHBox(state, more))
}

// row shows d's name and host, with actions at the end.
func row(d discovery.Device, actions fyne.CanvasObject) fyne.CanvasObject {
	name := widget.NewLabelWithStyle(d.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	host := widget.NewLabel(d.Host)
	host.Importance = widget.LowImportance
	return container.NewBorder(nil, nil, nil, actions, container.NewHBox(name, host))
}

func heading(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	l.SizeName = theme.SizeNameSubHeadingText
	return l
}

func indexOf(devices []discovery.Device, id string) int {
	return slices.IndexFunc(devices, func(d discovery.Device) bool { return d.ID == id })
}
