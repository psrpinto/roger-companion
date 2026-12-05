package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// showItemMenu shows the actions on the items selected at at, a position in
// the canvas, after a right-click on item id. As in Finder and Explorer, it
// selects the item alone first, unless it's selected already.
func (p *pane) showItemMenu(id widget.ListItemID, at fyne.Position) {
	if id < 0 || id >= len(p.entries) {
		return
	}
	if !p.selected[id] {
		p.tapped(id, 0)
	} else {
		p.focusList()
	}
	p.showMenu(p.itemMenu(), at)
}

// showFolderMenu shows the actions on the folder shown at at, a position in
// the canvas, after a right-click where there's no item. As in Finder and
// Explorer, it clears the selection first.
func (p *pane) showFolderMenu(at fyne.Position) {
	if p.dir == "" {
		return
	}
	p.focusList()
	clear(p.selected)
	p.anchor, p.cursor = -1, -1
	p.list.Refresh()
	p.updateActions()
	p.showMenu(p.folderMenu(), at)
}

// itemMenu returns the actions on the items selected. It offers what the
// pane's buttons do, enabled as they are, and Open for a folder.
func (p *pane) itemMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	if e, ok := p.selectedItem(); ok && e.Dir() {
		items = append(items, fyne.NewMenuItem(lang.L("Open"), p.openSelected))
	}
	// No separators: with so few items, they'd split almost every one off.
	items = append(items,
		menuItem(p.copy.Text, p.copy),
		menuItem(p.rename.Text, p.rename),
		menuItem(p.remove.Text, p.remove),
	)
	return fyne.NewMenu("", items...)
}

// folderMenu returns the actions on the folder shown.
func (p *pane) folderMenu() *fyne.Menu {
	return fyne.NewMenu("", menuItem(lang.L("New folder"), p.newFolder), menuItem(lang.L("Refresh"), p.refresh))
}

// menuItem returns a menu item labelled label that does what b does, enabled
// as b is, so the menu and the buttons follow the same rules.
func menuItem(label string, b *widget.Button) *fyne.MenuItem {
	item := fyne.NewMenuItem(label, b.OnTapped)
	item.Disabled = b.Disabled()
	return item
}

// showMenu shows menu at at, a position in the canvas.
func (p *pane) showMenu(menu *fyne.Menu, at fyne.Position) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		widget.ShowPopUpMenuAtPosition(menu, c, at)
	}
}

// focusList gives the list the focus, as a tap on one of its items does, so
// the keyboard reaches it.
func (p *pane) focusList() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.list); c != nil {
		c.Focus(p.list)
	}
}
