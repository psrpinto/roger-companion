package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// crumb is a folder on the path a pane shows.
type crumb struct {
	name string
	// icon, if set, shows before the name: the first crumb's, for the top
	// of this device's files.
	icon fyne.Resource
	path string
}

// breadcrumbs shows the path of the folder a pane shows: a button for each
// folder above it, which opens it, then the folder itself. When they don't
// fit, the first ones fold into a … button that lists them in a menu.
type breadcrumbs struct {
	widget.BaseWidget
	onOpen func(path string)
	// The rest is only used on the UI goroutine.
	crumbs []crumb
	// more lists the folded crumbs, the first `folded` ones.
	more   *widget.Button
	folded int
	// buttons open the crumbs above the folder shown, and seps go before
	// each crumb but the first, and after more.
	buttons []*widget.Button
	seps    []*widget.Label
	current *widget.Label
	box     *fyne.Container
}

// newBreadcrumbs returns breadcrumbs that call onOpen with a crumb's path when
// it's clicked.
func newBreadcrumbs(onOpen func(path string)) *breadcrumbs {
	b := &breadcrumbs{onOpen: onOpen}
	b.ExtendBaseWidget(b)
	b.more = widget.NewButton("…", b.showFolded)
	b.more.Importance = widget.LowImportance
	b.current = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	b.current.Truncation = fyne.TextTruncateEllipsis
	b.box = container.New(&crumbsLayout{b})
	b.set(nil)
	return b
}

func (b *breadcrumbs) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.box)
}

// set shows crumbs, the last of them the folder shown.
func (b *breadcrumbs) set(crumbs []crumb) {
	b.crumbs = crumbs
	b.buttons, b.seps = nil, nil
	objects := []fyne.CanvasObject{b.more, newSep()}
	for i, c := range crumbs {
		if i > 0 {
			sep := newSep()
			b.seps = append(b.seps, sep)
			objects = append(objects, sep)
		}
		if i == len(crumbs)-1 {
			break
		}
		button := widget.NewButtonWithIcon(c.name, c.icon, func() { b.onOpen(c.path) })
		button.Importance = widget.LowImportance
		b.buttons = append(b.buttons, button)
		objects = append(objects, button)
	}
	b.current.SetText("")
	if len(crumbs) > 0 {
		b.current.SetText(crumbs[len(crumbs)-1].name)
	}
	objects = append(objects, b.current)
	b.box.Objects = objects
	b.box.Refresh()
}

// names returns the crumbs' names.
func (b *breadcrumbs) names() []string {
	names := make([]string, len(b.crumbs))
	for i, c := range b.crumbs {
		names[i] = c.name
	}
	return names
}

// showFolded shows the folded crumbs in a menu under the … button.
func (b *breadcrumbs) showFolded() {
	items := make([]*fyne.MenuItem, b.folded)
	for i, c := range b.crumbs[:b.folded] {
		items[i] = fyne.NewMenuItem(c.name, func() { b.onOpen(c.path) })
		items[i].Icon = c.icon
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(b.more)
	if c == nil {
		return
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.more).AddXY(0, b.more.Size().Height)
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", items...), c, pos)
}

func newSep() *widget.Label {
	sep := widget.NewLabel("›")
	sep.Importance = widget.LowImportance
	return sep
}

// crumbsLayout lays out breadcrumbs in a row, folding the first crumbs into
// the … button when they don't all fit.
type crumbsLayout struct {
	b *breadcrumbs
}

func (l *crumbsLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	b := l.b
	n := len(b.crumbs)
	if n == 0 {
		for _, o := range b.box.Objects {
			o.Hide()
		}
		return
	}
	moreSep := b.box.Objects[1]
	sepWidth := moreSep.MinSize().Width
	// The folder shown at its full width, which its truncated label's
	// minimum isn't.
	current := fyne.MeasureText(b.current.Text, theme.TextSize(), b.current.TextStyle).Width + 2*theme.InnerPadding()
	width := func(folded int) float32 {
		w := current
		for i := folded; i < n-1; i++ {
			w += b.buttons[i].MinSize().Width + sepWidth
		}
		if folded > 0 {
			w += b.more.MinSize().Width + sepWidth
		}
		return w
	}
	// Fold as few as fit; the folder shown always stays, truncated if it
	// has to be.
	b.folded = 0
	for b.folded < n-1 && width(b.folded) > size.Width {
		b.folded++
	}

	x := float32(0)
	place := func(o fyne.CanvasObject, w float32) {
		show(o, true)
		h := o.MinSize().Height
		o.Move(fyne.NewPos(x, (size.Height-h)/2))
		o.Resize(fyne.NewSize(w, h))
		x += w
	}
	show(b.more, b.folded > 0)
	show(moreSep, b.folded > 0)
	if b.folded > 0 {
		place(b.more, b.more.MinSize().Width)
		place(moreSep, sepWidth)
	}
	for i := 0; i < n-1; i++ {
		visible := i >= b.folded
		show(b.buttons[i], visible)
		if i > 0 {
			show(b.seps[i-1], visible && i > b.folded)
		}
		if !visible {
			continue
		}
		if i > b.folded {
			place(b.seps[i-1], sepWidth)
		}
		place(b.buttons[i], b.buttons[i].MinSize().Width)
	}
	// With every crumb above folded, more's separator goes before it.
	if n > 1 {
		show(b.seps[n-2], b.folded < n-1)
		if b.folded < n-1 {
			place(b.seps[n-2], sepWidth)
		}
	}
	place(b.current, max(0, size.Width-x))
}

func (l *crumbsLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	b := l.b
	h := max(b.more.MinSize().Height, b.current.MinSize().Height)
	return fyne.NewSize(b.more.MinSize().Width+b.box.Objects[1].MinSize().Width+b.current.MinSize().Width, h)
}

// show shows or hides o, only when that changes it.
func show(o fyne.CanvasObject, visible bool) {
	if visible && !o.Visible() {
		o.Show()
	} else if !visible && o.Visible() {
		o.Hide()
	}
}
