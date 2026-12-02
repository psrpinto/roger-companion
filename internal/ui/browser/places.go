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
}

// mpcPlaces returns the MPC's places in f: its internal storage, then each
// drive plugged in, and the whole system if system is true.
func mpcPlaces(f files.FS, system bool) []place {
	var places []place
	if e, err := f.Stat(files.InternalStorage); err == nil && e.Dir() {
		places = append(places, place{lang.L("Internal storage"), files.InternalStorage})
	}
	drives, err := files.Drives(f)
	if err != nil {
		fyne.LogError("failed to list the MPC's drives", err)
	}
	for _, d := range drives {
		places = append(places, place{d.Name, d.Path})
	}
	if system {
		places = append(places, place{lang.L("Whole system"), "/"})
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
			names := make([]string, len(places))
			for i, r := range places {
				names[i] = r.name
			}
			p.placeMenu.SetOptions(names)
			switch {
			case len(places) == 0:
				p.dir = ""
				p.entries = nil
				p.list.Refresh()
				p.path.SetText("")
				p.syncPlace()
				p.updateActions()
				p.showStatus(lang.L("Couldn't find the MPC's storage."))
			case p.dir != "" && p.within(p.dir):
				name := ""
				if e, ok := p.selection(); ok {
					name = e.Name
				}
				p.load(p.dir, name)
			default:
				p.load(places[0].path, "")
			}
		})
	}()
}

// syncPlace shows the place of the folder shown in the menu.
func (p *pane) syncPlace() {
	if p.placeMenu == nil {
		return
	}
	p.syncing = true
	defer func() { p.syncing = false }()
	if r := p.placeOf(p.dir); r != nil && p.dir != "" {
		p.placeMenu.SetSelected(r.name)
	} else {
		p.placeMenu.ClearSelected()
	}
}

// choosePlace lists the place named name, chosen in the menu.
func (p *pane) choosePlace(name string) {
	if p.syncing {
		return
	}
	for _, r := range p.roots {
		if r.name == name {
			p.load(r.path, "")
			return
		}
	}
}
