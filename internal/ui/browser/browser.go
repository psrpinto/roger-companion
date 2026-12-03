// Package browser is a file manager for the active MPC: this device's files
// and the MPC's side by side, as in WinSCP's Commander, to copy between them,
// and to rename and delete files on either.
package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/mpc"
	"github.com/psrpinto/roger-companion/internal/ui/dialogs"
)

// do runs f on the UI goroutine. Tests replace it.
var do = fyne.Do

// Icon is the Browser's icon.
func Icon() fyne.Resource {
	return theme.FolderIcon()
}

// view shows this device's files and the MPC's side by side, and the copies
// between them under both.
type view struct {
	widget.BaseWidget
	body *fyne.Container
	// local and remote are the panes of this device's files and the MPC's,
	// nil until the MPC's files are open.
	local, remote *pane
	queue         *queue
	// placesOf returns the places of the MPC's files f, the whole system
	// included if system is true. Tests replace it.
	placesOf func(f files.FS, system bool) []place
}

// New returns a view of the files on this device and on the MPC client is
// logged in to. It reaches the MPC's files until the login ends.
func New(client *mpc.Client) fyne.CanvasObject {
	v := &view{body: container.NewStack(), placesOf: mpcPlaces}
	v.ExtendBaseWidget(v)
	v.open(client)
	return v
}

func (v *view) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.body)
}

// open opens the MPC's files, then shows them next to this device's.
func (v *view) open(client *mpc.Client) {
	go func() {
		session, err := client.Files()
		if err != nil {
			select {
			case <-client.Done():
				// The guide that covers the view says why the app isn't
				// connected any more.
			default:
				fyne.LogError("failed to open the MPC's files", err)
				do(func() { v.failed(client) })
			}
			return
		}
		go func() {
			<-client.Done()
			session.Close()
		}()
		do(func() { v.show(files.Local(), files.Remote(session)) })
	}()
}

// failed says the MPC's files couldn't be opened, with a button that tries
// again.
func (v *view) failed(client *mpc.Client) {
	message := widget.NewLabel(lang.L("Couldn't open the MPC's files."))
	again := widget.NewButton(lang.L("Try again"), func() {
		v.body.Objects = nil
		v.body.Refresh()
		v.open(client)
	})
	again.Importance = widget.HighImportance
	v.body.Objects = []fyne.CanvasObject{container.NewCenter(container.NewVBox(message, container.NewCenter(again)))}
	v.body.Refresh()
}

// show shows local, this device's files, next to remote, the MPC's.
func (v *view) show(local, remote files.FS) {
	v.queue = newQueue()
	v.local = newPane(local, lang.L("This device"), lang.L("this device"), lang.L("Copy to MPC"), true, nil)
	v.remote = newPane(remote, lang.L("MPC"), lang.L("the MPC"), lang.L("Copy to this device"), false,
		func() []place { return v.placesOf(remote, systemFiles()) })
	v.remote.hidden = systemFiles()
	v.local.access = folderAccess
	v.local.onCopy = func(path string) { v.copy(v.local, path, v.remote) }
	v.remote.onCopy = func(path string) { v.copy(v.remote, path, v.local) }
	split := container.NewHSplit(container.NewPadded(v.local), container.NewPadded(v.remote))
	v.body.Objects = []fyne.CanvasObject{container.NewBorder(nil, container.NewPadded(v.queue.view), nil, nil, split)}
	v.body.Refresh()
	v.local.start()
	v.remote.start()
}

// Shown lists the folders shown again, since the files may have changed
// while the view didn't show, and so may the system files setting. Call it
// when the view shows again.
func (v *view) Shown() {
	if v.local != nil {
		v.local.reload()
		v.remote.hidden = systemFiles()
		v.remote.reload()
	}
}

// Dropped copies the files and folders at uris, dropped from another app, to
// the folder the MPC's pane shows.
func (v *view) Dropped(uris []fyne.URI) {
	if v.remote == nil {
		return
	}
	for _, u := range uris {
		if u.Scheme() == storage.NewFileURI("/").Scheme() {
			v.copy(v.local, u.Path(), v.remote)
		}
	}
}

// copy copies the item at path in from to the folder to shows. If something
// there has its name, it asks whether to replace it first.
func (v *view) copy(from *pane, path string, to *pane) {
	if to.dir == "" || to.refused {
		return
	}
	j := job{from: from, path: path, to: to, dir: to.dir}
	name := j.name()
	go func() {
		e, err := to.fs.Stat(to.fs.Join(j.dir, name))
		do(func() {
			if err != nil {
				// Nothing has its name, or the copy says why it can't.
				v.queue.add(j)
				return
			}
			message := lang.L("There's already a file named {{.Name}} there. It will be replaced.", map[string]any{"Name": name})
			if e.Dir() {
				message = lang.L("There's already a folder named {{.Name}} there. Files in it with the same names as the ones copied will be replaced.", map[string]any{"Name": name})
			}
			confirm := dialog.NewConfirm(lang.L("Replace {{.Name}}?", map[string]any{"Name": name}), message, func(ok bool) {
				if ok {
					v.queue.add(j)
				}
			}, windowOf(v))
			confirm.SetConfirmText(lang.L("Replace"))
			confirm.SetDismissText(lang.L("Cancel"))
			dialogs.Show(confirm)
		})
	}()
}
