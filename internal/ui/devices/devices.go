// Package devices is the list of MPCs found on the network.
package devices

import (
	"context"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/discovery"
	"github.com/psrpinto/roger-companion/internal/permission"
)

// List looks for MPCs on the network and lists them.
type List struct {
	ctx      context.Context
	onDenied func()
	start    sync.Once

	devices []discovery.Device
	list    *widget.List
	status  *widget.Label
	view    fyne.CanvasObject
}

// New returns the list. onDenied is called when the system refuses the app
// local network access. Searches stop when ctx is done.
func New(ctx context.Context, onDenied func()) *List {
	l := &List{ctx: ctx, onDenied: onDenied, status: widget.NewLabel(lang.L("Looking for MPCs…"))}
	l.list = widget.NewList(
		func() int { return len(l.devices) },
		func() fyne.CanvasObject {
			name := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			host := widget.NewLabel("")
			host.Importance = widget.LowImportance
			return container.NewBorder(nil, nil, nil, host, name)
		},
		func(i widget.ListItemID, row fyne.CanvasObject) {
			objects := row.(*fyne.Container).Objects
			objects[0].(*widget.Label).SetText(l.devices[i].Name)
			objects[1].(*widget.Label).SetText(l.devices[i].Host)
		},
	)
	// Rows lead nowhere yet.
	l.list.OnSelected = func(widget.ListItemID) { l.list.UnselectAll() }
	l.view = container.NewBorder(container.NewPadded(l.status), nil, nil, nil, l.list)
	return l
}

// View returns the list's view.
func (l *List) View() fyne.CanvasObject {
	return l.view
}

// Start starts looking for MPCs, unless it already has.
func (l *List) Start() {
	l.start.Do(func() {
		go discovery.Browse(l.ctx, func(devices []discovery.Device, err error) {
			fyne.Do(func() { l.update(devices, err) })
		})
	})
}

func (l *List) update(devices []discovery.Device, err error) {
	l.devices = devices
	l.list.Refresh()
	switch {
	case permission.IsDenied(err):
		l.onDenied()
	case err != nil:
		l.status.SetText(lang.L("Couldn't search the network: {{.Error}}", map[string]any{"Error": err}))
		l.status.Show()
	case len(devices) == 0:
		l.status.SetText(lang.L("Looking for MPCs…"))
		l.status.Show()
	default:
		l.status.Hide()
	}
}
