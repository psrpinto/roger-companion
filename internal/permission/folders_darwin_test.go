package permission

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderOf(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]Folder{
		filepath.Join(home, "Documents"):               Documents,
		filepath.Join(home, "Desktop", "kits"):         Desktop,
		filepath.Join(home, "Downloads", "a", "b.wav"): Downloads,
	} {
		if got, ok := FolderOf(path); !ok || got != want {
			t.Errorf("FolderOf(%q) = %q, %v; want %q", path, got, ok, want)
		}
	}
	for _, path := range []string{
		home,
		filepath.Join(home, "DocumentsOld"),
		filepath.Join(home, "Music"),
		"/Volumes",
		// The startup volume's link, not a mount.
		"/Volumes/Macintosh HD/Users",
		t.TempDir(),
	} {
		if got, ok := FolderOf(path); ok {
			t.Errorf("FolderOf(%q) = %q; want none", path, got)
		}
	}
}

func TestVolumeKind(t *testing.T) {
	for _, m := range volumes() {
		if got := volumeKind(m.Flags); got != RemovableVolumes && got != NetworkVolumes {
			t.Errorf("volumeKind of %v = %q", m.Mntonname, got)
		}
	}
}
