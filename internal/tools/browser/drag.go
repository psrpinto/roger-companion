package browser

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/popup"
)

// dragOffset is how far the card of what's dragged is from the pointer, down
// and to the right, so the pointer stays in sight.
var dragOffset = fyne.NewDelta(16, 8)

// dragged drags the items selected, after selecting item id alone if it isn't
// selected, as Finder and Explorer do. e says where the pointer is.
func (p *pane) dragged(id widget.ListItemID, e *fyne.DragEvent) {
	if p.dragging == nil {
		if !p.selected[id] {
			p.tapped(id, 0)
		}
		p.dragging = p.selectedItems()
		if p.dragging == nil {
			return
		}
	}
	p.dragAt = e.AbsolutePosition
	if p.onDrag != nil {
		p.onDrag(p.dragging, p.dragAt)
	}
}

// dragEnded drops the items dragged where the pointer was last.
func (p *pane) dragEnded() {
	items := p.dragging
	p.dragging = nil
	if items != nil && p.onDrop != nil {
		p.onDrop(items, p.dragAt)
	}
}

// dropTarget is where items dragged would go if dropped: the folder dir in
// pane, shown by what's at pos, of size size, in the canvas: the pane's list,
// a folder in it, or a breadcrumb.
type dropTarget struct {
	pane *pane
	dir  string
	pos  fyne.Position
	size fyne.Size
}

// showDropTarget outlines the part of the pane at pos, of size size, in the
// canvas, where what's dragged would go if dropped, or hides the outline if
// shown is false.
func (p *pane) showDropTarget(shown bool, pos fyne.Position, size fyne.Size) {
	if !shown {
		show(p.target, false)
		return
	}
	th := p.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	p.target.FillColor = th.Color(theme.ColorNameHover, v)
	p.target.StrokeColor = th.Color(theme.ColorNamePrimary, v)
	p.target.StrokeWidth = 2
	p.target.CornerRadius = th.Size(theme.SizeNameInputRadius)
	p.target.Move(pos.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(p.overlay)))
	p.target.Resize(size)
	p.target.Show()
	// The layer, not the outline: Fyne repaints an object only once it has
	// drawn it, which it never does while it's hidden.
	p.overlay.Refresh()
}

// newDropTarget returns the outline of where what's dragged would go, in a
// layer over a pane.
func newDropTarget() (*canvas.Rectangle, *fyne.Container) {
	r := canvas.NewRectangle(color.Transparent)
	r.Hide()
	return r, container.NewWithoutLayout(r)
}

// itemAt returns the item at at, a position in the canvas, and where its row
// is, cut to the list, if there's one there. It asks the rows the list shows
// where they are, rather than working it out from the List's layout.
func (p *pane) itemAt(at fyne.Position) (id widget.ListItemID, pos fyne.Position, size fyne.Size, ok bool) {
	if !p.list.Visible() {
		return 0, pos, size, false
	}
	d := fyne.CurrentApp().Driver()
	listPos, listSize := d.AbsolutePositionForObject(p.list), p.list.Size()
	if !inside(at, listPos, listSize) {
		return 0, pos, size, false
	}
	for r := range p.rows {
		rowPos := d.AbsolutePositionForObject(r)
		// A row the List keeps for later isn't in the window, which the
		// driver reports as its top left corner, never inside the list.
		if rowPos.IsZero() || !r.Visible() || r.id < 0 || r.id >= len(p.entries) || !inside(at, rowPos, r.Size()) {
			continue
		}
		// The list scrolls, so it shows part of the rows at its edges.
		top := max(listPos.Y, rowPos.Y)
		bottom := min(listPos.Y+listSize.Height, rowPos.Y+r.Size().Height)
		return r.id, fyne.NewPos(listPos.X, top), fyne.NewSize(listSize.Width, bottom-top), true
	}
	return 0, pos, size, false
}

// inside says whether at is inside the rectangle at pos, of size size.
func inside(at, pos fyne.Position, size fyne.Size) bool {
	return at.X >= pos.X && at.X < pos.X+size.Width && at.Y >= pos.Y && at.Y < pos.Y+size.Height
}

// dragCard shows what's dragged, next to the pointer.
type dragCard struct {
	// layer holds the card, over the panes.
	layer *fyne.Container
	card  *popup.Card
	icon  *widget.Icon
	label *widget.Label
}

func newDragCard() *dragCard {
	d := &dragCard{icon: widget.NewIcon(nil), label: widget.NewLabel("")}
	d.card = popup.NewCard(container.NewHBox(d.icon, d.label))
	d.card.Hide()
	d.layer = container.NewWithoutLayout(d.card)
	return d
}

// show shows items, dragged, next to at, a position in the canvas.
func (d *dragCard) show(items []files.Entry, at fyne.Position) {
	icon := theme.FileIcon()
	text := lang.L("{{.Count}} items", map[string]any{"Count": len(items)})
	if len(items) == 1 {
		text = items[0].Name
		if items[0].Dir() {
			icon = theme.FolderIcon()
		}
	}
	d.icon.SetResource(icon)
	d.label.SetText(text)
	size := d.card.MinSize()
	d.card.Resize(size)
	// The card stays in the view, however close to its edge the pointer.
	pos := at.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(d.layer)).Add(dragOffset)
	bounds := d.layer.Size()
	pos.X = max(0, min(pos.X, bounds.Width-size.Width))
	pos.Y = max(0, min(pos.Y, bounds.Height-size.Height))
	d.card.Move(pos)
	d.card.Show()
	// Fyne repaints an object only once it has drawn it, which it never
	// does while it's hidden, so the layer is refreshed.
	d.layer.Refresh()
}

func (d *dragCard) hide() {
	d.card.Hide()
}

// dragged shows items, dragged from from, at at, a position in the canvas,
// and where they'd go if dropped there, if they can.
func (v *view) dragged(from *pane, items []files.Entry, at fyne.Position) {
	v.drag.show(items, at)
	t, ok := v.targetAt(from, items, at)
	ok = ok && t.pane.writableAt(t.dir) && (t.pane != from || from.readOnlyOf(items) == nil)
	for _, p := range []*pane{v.local, v.remote} {
		p.showDropTarget(ok && p == t.pane, t.pos, t.size)
	}
}

// dropped copies items, dragged from from and dropped at at, a position in
// the canvas, to the folder there in the other pane, or moves them to the
// folder there in the same pane.
func (v *view) dropped(from *pane, items []files.Entry, at fyne.Position) {
	v.drag.hide()
	for _, p := range []*pane{v.local, v.remote} {
		p.showDropTarget(false, fyne.Position{}, fyne.Size{})
	}
	t, ok := v.targetAt(from, items, at)
	if !ok {
		return
	}
	if t.pane == from {
		from.move(items, t.dir)
		return
	}
	paths := make([]string, len(items))
	for i, e := range items {
		paths[i] = from.fs.Join(from.dir, e.Name)
	}
	v.drop(from, paths, t.pane, t.dir)
}

// targetAt returns where items, dragged from from, would go if dropped at at,
// a position in the canvas: the folder of the breadcrumb there, or the folder
// there in a pane's list, or else the folder the other pane shows. Items
// dropped on themselves, or on the folder they're in, go nowhere.
func (v *view) targetAt(from *pane, items []files.Entry, at fyne.Position) (dropTarget, bool) {
	to := v.paneAt(at)
	if to == nil || to.dir == "" {
		return dropTarget{}, false
	}
	t := dropTarget{pane: to, dir: to.dir}
	if dir, pos, size, ok := to.crumbs.crumbAt(at); ok {
		t.dir, t.pos, t.size = dir, pos, size
	} else if id, pos, size, ok := to.itemAt(at); ok && to.entries[id].Dir() &&
		(to != from || !slices.ContainsFunc(items, func(e files.Entry) bool { return e.Name == to.entries[id].Name })) {
		t.dir, t.pos, t.size = to.fs.Join(to.dir, to.entries[id].Name), pos, size
	} else {
		t.pos, t.size = fyne.CurrentApp().Driver().AbsolutePositionForObject(to.listing), to.listing.Size()
	}
	if to == from && t.dir == from.dir {
		return dropTarget{}, false
	}
	return t, true
}

// paneAt returns the pane at at, a position in the canvas, or nil.
func (v *view) paneAt(at fyne.Position) *pane {
	d := fyne.CurrentApp().Driver()
	for _, p := range []*pane{v.local, v.remote} {
		if inside(at, d.AbsolutePositionForObject(p), p.Size()) {
			return p
		}
	}
	return nil
}

// move moves items, in the folder shown, to dir, stopping at the first it
// can't. It doesn't move them out of a read-only place, or into one, and
// says so.
func (p *pane) move(items []files.Entry, dir string) {
	if r := p.readOnlyAt(dir); r != nil {
		p.showStatus(lang.L("Can't move to {{.Place}}: it's read-only.", map[string]any{"Place": r.name}))
		return
	}
	if r := p.readOnlyOf(items); r != nil {
		p.showStatus(lang.L("Can't move from {{.Place}}: it's read-only.", map[string]any{"Place": r.name}))
		return
	}
	src := p.dir
	p.change(func() (string, error) {
		for _, e := range items {
			if err := p.fs.Rename(p.fs.Join(src, e.Name), p.fs.Join(dir, e.Name)); err != nil {
				return lang.L("Couldn't move {{.Name}}.", map[string]any{"Name": e.Name}), err
			}
		}
		return "", nil
	})
}

// readOnlyOf returns the read-only place one of items, in the folder shown,
// is in, or nil if none is.
func (p *pane) readOnlyOf(items []files.Entry) *place {
	for _, e := range items {
		if r := p.readOnlyAt(p.fs.Join(p.dir, e.Name)); r != nil {
			return r
		}
	}
	return nil
}
