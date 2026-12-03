package browser

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// pane shows a folder of this device or of the MPC, and copies, renames and
// deletes what's in it.
type pane struct {
	widget.BaseWidget
	fs files.FS
	// place names where the files are in messages, such as "the MPC".
	place string
	// onCopy copies the item at path to the other pane.
	onCopy func(path string)
	// places returns the places the pane offers, and keeps to, or is nil
	// for a pane that goes anywhere. It's called off the UI goroutine.
	places func() []place
	// access, if set, is told how each listing went, and returns what to
	// say if the system didn't let the app list the folder: how to allow
	// it in the system's settings. It's called off the UI goroutine.
	access func(dir string, err error) string
	// The rest is only used on the UI goroutine.
	// hidden says whether files whose names start with a dot show.
	hidden bool
	// roots are the places offered, as last found.
	roots []place
	// syncing is true while the places menu is set to the folder shown.
	syncing bool
	// dir is the folder shown, empty until the first one is listed.
	dir string
	// entries are dir's files and folders, as listed.
	entries  []files.Entry
	selected widget.ListItemID
	// loads counts the listings started, so only the last one shows.
	loads int

	content fyne.CanvasObject
	list    *fileList
	path    *widget.Entry
	status  *widget.Label
	// refused says the system didn't let the app list dir. refusal then
	// shows why, and how to allow it, in place of the list.
	refused bool
	refusal *fyne.Container
	// refusalText says why the system refused, on the refusal.
	refusalText                                  *widget.Label
	up, refresh, copy, newFolder, rename, remove *widget.Button
	// placeMenu chooses a place, if the pane has places.
	placeMenu *widget.Select
}

// newPane returns a pane of f's files, titled title, that names them where in
// messages. Its copy button is labelled copyLabel. left says the pane is on
// the left, so the other pane is to its right. If places isn't nil, the pane
// offers the places it returns in a menu, and shows nothing outside them.
func newPane(f files.FS, title, where, copyLabel string, left bool, places func() []place) *pane {
	p := &pane{fs: f, place: where, places: places, selected: -1}
	p.ExtendBaseWidget(p)

	p.list = newFileList(func() int { return len(p.entries) },
		func() fyne.CanvasObject { return newRow(p.list.Select, p.open) },
		func(id widget.ListItemID, o fyne.CanvasObject) { o.(*row).set(id, p.entries[id]) },
		func() { p.open(p.selected) })
	p.list.OnSelected = func(id widget.ListItemID) {
		p.selected = id
		p.updateActions()
	}
	p.list.OnUnselected = func(widget.ListItemID) {
		p.selected = -1
		p.updateActions()
	}

	p.path = widget.NewEntry()
	p.path.OnSubmitted = func(typed string) {
		dir, ok := p.fs.Clean(strings.TrimSpace(typed))
		if !ok {
			p.showStatus(lang.L("Type a full path, starting from the top folder."))
			return
		}
		p.load(dir, "")
	}
	p.up = widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() {
		if p.dir != "" {
			p.load(p.fs.Parent(p.dir), p.fs.Base(p.dir))
		}
	})
	p.refresh = widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), p.reload)
	for _, b := range []*widget.Button{p.up, p.refresh} {
		b.Importance = widget.LowImportance
	}

	// The copy button's arrow points at the other pane, where copies go.
	copyIcon := theme.NavigateBackIcon()
	if left {
		copyIcon = theme.NavigateNextIcon()
	}
	p.copy = widget.NewButtonWithIcon(copyLabel, copyIcon, func() {
		if e, ok := p.selection(); ok {
			p.onCopy(p.fs.Join(p.dir, e.Name))
		}
	})
	p.copy.Importance = widget.HighImportance
	// Fyne has no tooltips, so the only button without a label is New
	// folder, whose icon is common.
	p.newFolder = widget.NewButtonWithIcon("", theme.FolderNewIcon(), p.askNewFolder)
	p.newFolder.Importance = widget.LowImportance
	p.rename = widget.NewButton(lang.L("Rename"), p.askRename)
	p.remove = widget.NewButton(lang.L("Delete"), p.askDelete)

	p.status = widget.NewLabel("")
	p.status.Wrapping = fyne.TextWrapWord
	p.status.Importance = widget.DangerImportance
	p.status.Hide()
	p.refusalText = widget.NewLabel("")
	p.refusalText.Wrapping = fyne.TextWrapWord
	p.refusalText.Alignment = fyne.TextAlignCenter
	openSettings := widget.NewButton(lang.L("Open System Settings"), func() {
		permissions.OpenFolderSettings(fyne.CurrentApp())
	})
	margin := 4 * theme.Padding()
	p.refusal = container.New(layout.NewCustomPaddedLayout(0, 0, margin, margin),
		container.NewVBox(layout.NewSpacer(), p.refusalText, container.NewCenter(openSettings), layout.NewSpacer()))
	p.refusal.Hide()

	var heading fyne.CanvasObject = widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	if places != nil {
		p.placeMenu = widget.NewSelect(nil, p.choosePlace)
		heading = container.NewBorder(nil, nil, heading, nil, p.placeMenu)
	}
	location := container.NewBorder(nil, nil, p.up, container.NewHBox(p.refresh, p.newFolder), p.path)
	top := container.NewVBox(heading, location, header(), widget.NewSeparator())
	// The panes mirror each other: the copy buttons are next to each
	// other, between the panes, and the rest at the outer edges, so each
	// pane's buttons stay apart from the other's.
	edits := container.NewHBox(p.rename, p.remove)
	actions := container.NewHBox(p.copy, layout.NewSpacer(), edits)
	if left {
		p.copy.IconPlacement = widget.ButtonIconTrailingText
		actions = container.NewHBox(edits, layout.NewSpacer(), p.copy)
	}
	p.content = container.NewBorder(top, container.NewVBox(p.status, actions), nil, nil, container.NewStack(p.list, p.refusal))
	p.updateActions()
	return p
}

func (p *pane) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(p.content)
}

// start lists the folder the files start in: the first place, if the pane
// has places.
func (p *pane) start() {
	if p.places != nil {
		p.refreshPlaces()
		return
	}
	go func() {
		home, err := p.fs.Home()
		do(func() {
			if err != nil {
				p.showStatus(describe(lang.L("Couldn't open {{.Place}}'s files.", map[string]any{"Place": p.place}), err))
				return
			}
			p.load(home, "")
		})
	}()
}

// load lists dir, then shows it with the item named selectName selected, if
// there's one. If it can't, the folder shown stays, and the status says why.
func (p *pane) load(dir, selectName string) {
	p.loadSaying(dir, selectName, "")
}

// loadSaying loads dir as load does, and then says status, a problem, unless
// it's empty.
func (p *pane) loadSaying(dir, selectName, status string) {
	if !p.within(dir) {
		p.path.SetText(p.dir)
		p.showStatus(lang.L("Only the MPC's storage and drives are shown. To see everything, turn on system files in Settings › Browser."))
		return
	}
	p.loads++
	load := p.loads
	go func() {
		entries, err := p.fs.ReadDir(dir)
		refused := ""
		if p.access != nil {
			refused = p.access(dir, err)
		}
		do(func() {
			if load != p.loads {
				return
			}
			if refused != "" {
				p.showRefusal(dir, refused)
				return
			}
			if err != nil {
				p.path.SetText(p.dir)
				p.showStatus(describe(lang.L("Couldn't open {{.Name}}.", map[string]any{"Name": dir}), err))
				return
			}
			p.show(dir, entries, selectName)
			if status != "" {
				p.showStatus(status)
			}
		})
	}()
}

// reload lists the folder shown again, keeping the selection, and finds the
// places again, if the pane has places.
func (p *pane) reload() {
	if p.dir == "" || p.places != nil {
		p.start()
		return
	}
	name := ""
	if e, ok := p.selection(); ok {
		name = e.Name
	}
	p.load(p.dir, name)
}

// show shows entries, dir's files and folders, with the item named selectName
// selected, if there's one. Hidden files, whose names start with a dot, show
// only if hidden is true, and folders come first.
func (p *pane) show(dir string, entries []files.Entry, selectName string) {
	if !p.hidden {
		entries = slices.DeleteFunc(entries, func(e files.Entry) bool { return strings.HasPrefix(e.Name, ".") })
	}
	slices.SortFunc(entries, func(a, b files.Entry) int {
		if a.Dir() != b.Dir() {
			if a.Dir() {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Name, b.Name))
	})
	moved := dir != p.dir
	p.dir = dir
	p.entries = entries
	p.refused = false
	p.refusal.Hide()
	p.list.Show()
	p.path.SetText(dir)
	p.hideStatus()
	p.list.UnselectAll()
	p.selected = -1
	p.list.Refresh()
	if moved {
		p.list.ScrollToTop()
	}
	if i := slices.IndexFunc(entries, func(e files.Entry) bool { return e.Name == selectName }); selectName != "" && i >= 0 {
		p.list.Select(i)
	}
	p.syncPlace()
	p.updateActions()
}

// showRefusal shows dir, which the system didn't let the app list, with why
// in place of its files: text, which says how to allow it. Refresh tries
// again.
func (p *pane) showRefusal(dir, text string) {
	p.dir = dir
	p.entries = nil
	p.refused = true
	p.path.SetText(dir)
	p.hideStatus()
	p.list.UnselectAll()
	p.selected = -1
	p.list.Refresh()
	p.list.Hide()
	p.refusalText.SetText(text)
	p.refusal.Show()
	p.updateActions()
}

// open opens item id if it's a folder.
func (p *pane) open(id widget.ListItemID) {
	if id < 0 || id >= len(p.entries) || !p.entries[id].Dir() {
		return
	}
	p.load(p.fs.Join(p.dir, p.entries[id].Name), "")
}

// selection returns the item selected, if there's one.
func (p *pane) selection() (files.Entry, bool) {
	if p.selected < 0 || p.selected >= len(p.entries) {
		return files.Entry{}, false
	}
	return p.entries[p.selected], true
}

// updateActions enables the actions that can be done.
func (p *pane) updateActions() {
	_, selected := p.selection()
	for _, b := range []*widget.Button{p.copy, p.rename, p.remove} {
		if selected {
			b.Enable()
		} else {
			b.Disable()
		}
	}
	if p.dir == "" || p.refused {
		p.newFolder.Disable()
	} else {
		p.newFolder.Enable()
	}
	if parent := p.fs.Parent(p.dir); p.dir == "" || parent == p.dir || !p.within(parent) {
		p.up.Disable()
	} else {
		p.up.Enable()
	}
}

// showStatus says text, a problem, under the listing.
func (p *pane) showStatus(text string) {
	p.status.SetText(text)
	p.status.Show()
}

func (p *pane) hideStatus() {
	p.status.Hide()
}

// askNewFolder asks for a name, and creates a folder with it.
func (p *pane) askNewFolder() {
	p.askName(lang.L("New folder"), lang.L("Create"), "", func(name string) {
		p.change(func() error { return p.fs.Mkdir(p.fs.Join(p.dir, name)) },
			lang.L("Couldn't create {{.Name}}.", map[string]any{"Name": name}), name)
	})
}

// askRename asks for a new name for the item selected, and renames it.
func (p *pane) askRename() {
	e, ok := p.selection()
	if !ok {
		return
	}
	p.askName(lang.L("Rename"), lang.L("Rename"), e.Name, func(name string) {
		if name == e.Name {
			return
		}
		p.change(func() error { return p.fs.Rename(p.fs.Join(p.dir, e.Name), p.fs.Join(p.dir, name)) },
			lang.L("Couldn't rename {{.Name}}.", map[string]any{"Name": e.Name}), name)
	})
}

// askDelete asks whether to delete the item selected, and deletes it.
func (p *pane) askDelete() {
	e, ok := p.selection()
	if !ok {
		return
	}
	message := lang.L("{{.Name}} will be deleted from {{.Place}}. This can't be undone.", map[string]any{"Name": e.Name, "Place": p.place})
	if e.Dir() && !e.Link {
		message = lang.L("{{.Name}} and everything in it will be deleted from {{.Place}}. This can't be undone.", map[string]any{"Name": e.Name, "Place": p.place})
	}
	confirm := dialog.NewConfirm(lang.L("Delete {{.Name}}?", map[string]any{"Name": e.Name}), message, func(ok bool) {
		if ok {
			p.change(func() error { return p.fs.RemoveAll(p.fs.Join(p.dir, e.Name)) },
				lang.L("Couldn't delete {{.Name}}.", map[string]any{"Name": e.Name}), "")
		}
	}, windowOf(p))
	confirm.SetConfirmText(lang.L("Delete"))
	confirm.SetDismissText(lang.L("Cancel"))
	confirm.SetConfirmImportance(widget.DangerImportance)
	dialogs.Show(confirm)
}

// nameDialogWidth is the width of the dialog that asks for a name, which
// fits most file names without scrolling.
const nameDialogWidth = 480

// askName asks for a name in a dialog titled title, filled with name, and
// calls done with it once the user confirms with the button labelled confirm,
// or presses Return. It's a dialog of its own rather than Fyne's form dialog,
// whose label column and validation tick crowded the name.
func (p *pane) askName(title, confirm, name string, done func(string)) {
	entry := newNameEntry()
	entry.SetText(name)
	problem := widget.NewLabel("")
	problem.Wrapping = fyne.TextWrapWord
	problem.Importance = widget.DangerImportance
	problem.Hide()
	ok := widget.NewButtonWithIcon(confirm, theme.ConfirmIcon(), nil)
	ok.Importance = widget.HighImportance
	// Fyne puts the buttons right under the content: space them out.
	spaced := container.New(layout.NewCustomPaddedLayout(0, 2*theme.Padding(), 0, 0), container.NewVBox(entry, problem))
	d := dialog.NewCustomWithoutButtons(title, spaced, windowOf(p))
	resize := func() { d.Resize(fyne.NewSize(nameDialogWidth, d.MinSize().Height)) }
	// An empty name only disables the button: saying "Type a name" before
	// the user typed anything would be a scold.
	// check shows whether text is a valid name, and says so.
	check := func(text string) bool {
		err := validName(text)
		if err != nil && strings.TrimSpace(text) != "" {
			problem.SetText(err.Error())
			problem.Show()
		} else {
			problem.Hide()
		}
		if err != nil {
			ok.Disable()
		} else {
			ok.Enable()
		}
		resize()
		return err == nil
	}
	submit := func() {
		if check(entry.Text) {
			d.Hide()
			done(strings.TrimSpace(entry.Text))
		}
	}
	ok.OnTapped = submit
	entry.OnSubmitted = func(string) { submit() }
	entry.OnChanged = func(text string) { check(text) }
	entry.onEscape = d.Hide
	d.SetButtons([]fyne.CanvasObject{widget.NewButtonWithIcon(lang.L("Cancel"), theme.CancelIcon(), d.Hide), ok})
	check(name)
	dialogs.Show(d)
	resize()
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		c.Focus(entry)
	}
}

// nameEntry is the entry of the dialog that asks for a name. It has the
// focus, so Esc reaches it rather than the window: it calls onEscape.
type nameEntry struct {
	widget.Entry
	onEscape func()
}

func newNameEntry() *nameEntry {
	e := &nameEntry{}
	e.ExtendBaseWidget(e)
	return e
}

func (e *nameEntry) TypedKey(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyEscape {
		e.onEscape()
		return
	}
	e.Entry.TypedKey(k)
}

// validName checks a name typed for a file or folder.
func validName(name string) error {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return errors.New(lang.L("Type a name."))
	case strings.ContainsAny(name, `/\`):
		return errors.New(lang.L("A name can't contain / or \\."))
	case name == "." || name == "..":
		return errors.New(lang.L("Choose another name."))
	}
	return nil
}

// change makes a change to the files with act, then lists the folder again,
// with the item named selectName selected. If act fails, the status says so,
// with failed.
func (p *pane) change(act func() error, failed, selectName string) {
	dir := p.dir
	go func() {
		err := act()
		do(func() {
			if dir != p.dir {
				return
			}
			status := ""
			if err != nil {
				status = describe(failed, err)
			}
			p.loadSaying(dir, selectName, status)
		})
	}()
}

// fileList is a list that opens the item selected on Return or Enter.
type fileList struct {
	widget.List
	onEnter func()
}

func newFileList(length func() int, create func() fyne.CanvasObject, update func(widget.ListItemID, fyne.CanvasObject), onEnter func()) *fileList {
	l := &fileList{onEnter: onEnter}
	l.Length, l.CreateItem, l.UpdateItem = length, create, update
	l.ExtendBaseWidget(l)
	return l
}

func (l *fileList) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		l.onEnter()
		return
	}
	l.List.TypedKey(e)
}

// windowOf returns the window o shows in.
func windowOf(o fyne.CanvasObject) fyne.Window {
	c := fyne.CurrentApp().Driver().CanvasForObject(o)
	for _, w := range fyne.CurrentApp().Driver().AllWindows() {
		if w.Canvas() == c {
			return w
		}
	}
	return nil
}
