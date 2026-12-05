package browser

import (
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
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

// itemMenu returns the actions on the items selected, and Open for a folder.
func (p *pane) itemMenu() *fyne.Menu {
	var items []*fyne.MenuItem
	if e, ok := p.selectedItem(); ok && e.Dir() {
		items = append(items, fyne.NewMenuItem(lang.L("Open"), p.openSelected))
	}
	// No separators: with so few items, they'd split almost every one off.
	items = append(items,
		p.copy.menuItem(),
		p.rename.menuItem(),
		p.remove.menuItem(),
	)
	return fyne.NewMenu("", items...)
}

// folderMenu returns the actions on the folder shown.
func (p *pane) folderMenu() *fyne.Menu {
	return fyne.NewMenu("", buttonItem(lang.L("New folder"), p.newFolder), buttonItem(lang.L("Refresh"), p.refresh))
}

// action is something the right-click menu offers on the items selected:
// its label, what it does, the keys that do it too, if any, and whether it
// can't be done now, which updateActions decides.
type action struct {
	label    string
	run      func()
	keys     []fyne.KeyboardShortcut
	disabled bool
}

// menuItem returns a menu item that does what a does, enabled as a is, and
// shows the first of its keys.
func (a *action) menuItem() *fyne.MenuItem {
	item := fyne.NewMenuItem(a.label, a.run)
	item.Disabled = a.disabled
	if len(a.keys) > 0 {
		item.Shortcut = a.keys[0]
	}
	return item
}

// renameKeys rename the item selected: F2, as in Explorer and Linux's file
// managers. Finder's Return opens the item selected here, as in Explorer.
var renameKeys = []fyne.KeyboardShortcut{&desktop.CustomShortcut{KeyName: fyne.KeyF2}}

// deleteKeys returns the keys that delete the items selected: on macOS, the
// key labelled delete (⌫), forward delete (⌦) and Finder's ⌘⌫; elsewhere,
// Delete. Backspace isn't one there: in Explorer it goes back a folder.
func deleteKeys() []fyne.KeyboardShortcut {
	if runtime.GOOS == "darwin" {
		return []fyne.KeyboardShortcut{
			&desktop.CustomShortcut{KeyName: fyne.KeyBackspace},
			&desktop.CustomShortcut{KeyName: fyne.KeyDelete},
			&desktop.CustomShortcut{KeyName: fyne.KeyBackspace, Modifier: fyne.KeyModifierSuper},
		}
	}
	return []fyne.KeyboardShortcut{&desktop.CustomShortcut{KeyName: fyne.KeyDelete}}
}

// shortcut does the action on the items selected that s is one of the keys
// of, if it can be done now.
func (p *pane) shortcut(s fyne.KeyboardShortcut) {
	for _, a := range []*action{p.copy, p.rename, p.remove} {
		for _, k := range a.keys {
			if k.Key() == s.Key() && k.Mod() == s.Mod() {
				if !a.disabled {
					a.run()
				}
				return
			}
		}
	}
}

// buttonItem returns a menu item labelled label that does what b does,
// enabled as b is, so the menu and the buttons follow the same rules.
func buttonItem(label string, b *widget.Button) *fyne.MenuItem {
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
