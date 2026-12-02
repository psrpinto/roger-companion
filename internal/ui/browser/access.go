package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"

	"github.com/psrpinto/roger-companion/internal/files"
	"github.com/psrpinto/roger-companion/internal/permission"
	"github.com/psrpinto/roger-companion/internal/ui/permissions"
)

// folderAccess records whether the system let the app list dir, a folder of
// this device, where err is the listing's error. If the system refused, it
// returns what to say: how to allow it. It runs off the UI goroutine.
func folderAccess(dir string, err error) string {
	f, ok := permission.FolderOf(dir)
	if !ok || (err != nil && files.ProblemOf(err) != files.Denied) {
		return ""
	}
	if err != nil {
		// The folder's own permissions may be what refused, not the
		// system: the folder macOS asks about tells which. The system has
		// answered for it, so checking doesn't ask again.
		if allowed, checked := permission.CheckFolder(f); !checked || allowed {
			return ""
		}
	}
	a := fyne.CurrentApp()
	permissions.SetFolderAllowed(a, f, err == nil)
	if err == nil {
		return ""
	}
	return lang.L("macOS didn't allow the app to open this folder. To allow it, turn on {{.Setting}} under {{.App}} in System Settings › Privacy & Security › Files and Folders, then choose Quit & Reopen when macOS asks.",
		map[string]any{"Setting": permissions.FolderSetting(f), "App": a.Metadata().Name})
}
