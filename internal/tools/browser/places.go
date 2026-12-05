package browser

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger-companion/internal/files"
)

// place is a folder the MPC's pane offers in its menu, such as a drive.
type place struct {
	name, path string
	// readOnly says the pane changes nothing in it: it doesn't create,
	// rename, delete or copy files there.
	readOnly bool
}

// mpcPlaces returns the MPC's places in f: its internal storage, its factory
// content, then each drive plugged in, and the whole system if system is true.
func mpcPlaces(f files.FS, system bool) []place {
	var places []place
	if e, err := f.Stat(files.InternalStorage); err == nil && e.Dir() {
		places = append(places, place{name: lang.L("Internal storage"), path: files.InternalStorage})
	}
	if e, err := f.Stat(files.FactoryContent); err == nil && e.Dir() {
		places = append(places, place{name: lang.L("Factory content"), path: files.FactoryContent, readOnly: true})
	}
	drives, err := files.Drives(f)
	if err != nil {
		fyne.LogError("failed to list the MPC's drives", err)
	}
	for _, d := range drives {
		places = append(places, place{name: d.Name, path: d.Path})
	}
	if system {
		places = append(places, place{name: lang.L("Whole system"), path: "/"})
	}
	return places
}

// within says whether dir is in one of the places, or anywhere for a pane
// without places. It goes by the path, so a link can lead outside.
func (p *pane) within(dir string) bool {
	if p.places == nil {
		return true
	}
	return p.placeOf(dir) != nil
}

// writable says whether the pane can change the folder it shows: it shows
// one, the system let the app list it, and it isn't in a read-only place.
func (p *pane) writable() bool {
	return p.writableAt(p.dir)
}

// writableAt says whether files can be changed in dir, a folder the pane
// shows or one in or above it.
func (p *pane) writableAt(dir string) bool {
	return dir != "" && !p.refused && p.readOnlyAt(dir) == nil
}

// readOnlyAt returns the read-only place dir is in, the innermost place
// counting, or nil.
func (p *pane) readOnlyAt(dir string) *place {
	if r := p.placeOf(dir); r != nil && r.readOnly {
		return r
	}
	return nil
}

// placeOf returns the place dir is in, the innermost if there are several,
// or nil.
func (p *pane) placeOf(dir string) *place {
	var found *place
	for i, r := range p.roots {
		if dir == r.path || r.path == "/" || strings.HasPrefix(dir, r.path+"/") {
			if found == nil || len(r.path) > len(found.path) {
				found = &p.roots[i]
			}
		}
	}
	return found
}

// refreshPlaces finds the places again, then lists the folder shown again,
// or the first place if the folder isn't in one any more.
func (p *pane) refreshPlaces() {
	go func() {
		places := p.places()
		do(func() {
			p.roots = places
			switch {
			case len(places) == 0:
				p.dir = ""
				p.entries = nil
				p.list.Refresh()
				p.crumbs.set(nil, nil)
				p.updateActions()
				p.showStatus(lang.L("Couldn't find the MPC's storage."))
			case p.dir != "" && p.within(p.dir):
				p.load(p.dir, p.selectedNames()...)
			default:
				p.load(places[0].path)
			}
		})
	}()
}

// placesMenu returns a menu of the places, with the folder shown's checked,
// or nil if there's only one, or none.
func (p *pane) placesMenu() *fyne.Menu {
	if len(p.roots) < 2 {
		return nil
	}
	current := p.placeOf(p.dir)
	items := make([]*fyne.MenuItem, len(p.roots))
	for i, r := range p.roots {
		items[i] = fyne.NewMenuItem(r.name, func() { p.load(r.path) })
		items[i].Checked = current != nil && current.path == r.path
	}
	return fyne.NewMenu("", items...)
}
