package permission

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Folders are the folders the system asks about, in the order System
// Settings lists them.
var Folders = []Folder{Desktop, Documents, Downloads, RemovableVolumes, NetworkVolumes}

// FoldersSettingsURL opens Files and Folders in System Settings, where the
// user turns each folder on or off for the app.
const FoldersSettingsURL = "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_FilesAndFolders"

// homeFolders are the folders in the user's home folder that macOS asks
// about, by name.
var homeFolders = map[Folder]string{Desktop: "Desktop", Documents: "Documents", Downloads: "Downloads"}

// FolderOf returns the folder the system asks about that path, a clean
// absolute path, is in, if it's in one. It doesn't read path, so it never
// raises the system's alert.
func FolderOf(path string) (Folder, bool) {
	if home, err := os.UserHomeDir(); err == nil {
		for f, name := range homeFolders {
			if within(path, filepath.Join(home, name)) {
				return f, true
			}
		}
	}
	// Other volumes are mounted under /Volumes. The startup volume's link
	// there, to /, isn't a mount, so it doesn't count.
	best := ""
	var flags uint32
	for _, m := range volumes() {
		name := unix.ByteSliceToString(m.Mntonname[:])
		if within(path, name) && len(name) > len(best) {
			best, flags = name, m.Flags
		}
	}
	if best == "" {
		return "", false
	}
	return volumeKind(flags), true
}

// CheckFolder reports whether the app may read f. It's checked is false if
// there's nothing to check it with, such as no drive plugged in. Reading
// makes macOS ask the user the first time, so call it only for folders the
// app has read before.
func CheckFolder(f Folder) (allowed, checked bool) {
	dir := ""
	if name, ok := homeFolders[f]; ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return false, false
		}
		dir = filepath.Join(home, name)
	} else {
		for _, m := range volumes() {
			if volumeKind(m.Flags) == f {
				dir = unix.ByteSliceToString(m.Mntonname[:])
				break
			}
		}
	}
	if dir == "" {
		return false, false
	}
	err := readable(dir)
	if errors.Is(err, fs.ErrPermission) {
		return false, true
	}
	return err == nil, err == nil
}

// readable tries to read dir's first entry.
func readable(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	if _, err := d.Readdirnames(1); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// volumes returns the volumes mounted under /Volumes. Listing the mounts
// reads nothing on them, so it never raises the system's alert.
func volumes() []unix.Statfs_t {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n == 0 {
		return nil
	}
	mounts := make([]unix.Statfs_t, n)
	n, err = unix.Getfsstat(mounts, unix.MNT_NOWAIT)
	if err != nil {
		return nil
	}
	var found []unix.Statfs_t
	for _, m := range mounts[:n] {
		if strings.HasPrefix(unix.ByteSliceToString(m.Mntonname[:]), "/Volumes/") {
			found = append(found, m)
		}
	}
	return found
}

// volumeKind returns the folder a volume mounted with flags counts as: a
// network volume unless it's local, and a removable one otherwise.
func volumeKind(flags uint32) Folder {
	if flags&unix.MNT_LOCAL == 0 {
		return NetworkVolumes
	}
	return RemovableVolumes
}

// within says whether path is dir or in it.
func within(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+"/")
}
