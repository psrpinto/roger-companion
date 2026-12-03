package files

import (
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/sys/unix"
)

func TestHidden(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"shown", "hidden"} {
		if err := Local().Mkdir(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := unix.Chflags(filepath.Join(dir, "hidden"), unix.UF_HIDDEN); err != nil {
		t.Fatal(err)
	}
	entries, err := Local().ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Hidden != (e.Name == "hidden") {
			t.Errorf("%s: Hidden = %v", e.Name, e.Hidden)
		}
	}

	// The top of the disk shows what Finder does, and /Volumes.
	entries, err = Local().ReadDir("/")
	if err != nil {
		t.Fatal(err)
	}
	var shown []string
	for _, e := range entries {
		if !e.Hidden {
			shown = append(shown, e.Name)
		}
	}
	for _, name := range []string{"Users", "Volumes"} {
		if !slices.Contains(shown, name) {
			t.Errorf("%s hidden at the top of the disk", name)
		}
	}
	if slices.Contains(shown, "usr") {
		t.Error("usr shown at the top of the disk")
	}
}
