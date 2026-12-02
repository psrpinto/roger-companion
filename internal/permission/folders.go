package permission

// Folder is a place on this device that the system asks the user about before
// the app may read it.
type Folder string

// The folders macOS asks about, as System Settings › Privacy & Security ›
// Files and Folders lists them.
const (
	Desktop          Folder = "desktop"
	Documents        Folder = "documents"
	Downloads        Folder = "downloads"
	RemovableVolumes Folder = "removableVolumes"
	NetworkVolumes   Folder = "networkVolumes"
)
