//go:build !darwin

package permission

// Folders are the folders the system asks about: none on this system.
var Folders []Folder

// FoldersSettingsURL opens the system's folder permissions. There are none on
// this system.
const FoldersSettingsURL = ""

// FolderOf returns the folder the system asks about that path is in. This
// system asks about none.
func FolderOf(string) (Folder, bool) {
	return "", false
}

// CheckFolder reports whether the app may read f: it always may on this
// system.
func CheckFolder(Folder) (allowed, checked bool) {
	return true, true
}
