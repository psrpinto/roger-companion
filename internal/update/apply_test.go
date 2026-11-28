package update

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestReplaceExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "install", appName)
	writeTestFile(t, target, "old")
	staged := &Staged{Version: "1.2.0", Path: filepath.Join(dir, "updates", "1.2.0", appName)}
	writeTestFile(t, staged.Path, "new")

	if err := replaceExecutable(target, staged.Path); err != nil {
		t.Fatal(err)
	}
	removeStaged(staged)

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("target contains %q, want %q", got, "new")
	}
	if fi, _ := os.Stat(target); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o755 {
		t.Errorf("target mode is %v, want 0755", fi.Mode().Perm())
	}
	if entries, _ := os.ReadDir(filepath.Dir(target)); len(entries) != 1 {
		t.Errorf("install dir has %d entries, want only the executable", len(entries))
	}
	if _, err := os.Stat(filepath.Dir(staged.Path)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("staged update wasn't removed: %v", err)
	}
}

func TestReplaceExecutableKeepsTargetOnFailure(t *testing.T) {
	target := filepath.Join(t.TempDir(), appName)
	writeTestFile(t, target, "old")

	if err := replaceExecutable(target, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("replaced with a missing file")
	}
	if got, _ := os.ReadFile(target); string(got) != "old" {
		t.Errorf("target contains %q, want %q", got, "old")
	}
}

func TestCheckExecutableWritable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, appName)
	writeTestFile(t, target, "app")
	if err := checkExecutableWritable(target); err != nil {
		t.Errorf("writable dir: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("check left %d entries, want only the executable", len(entries))
	}

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("directory permissions don't stop writes here")
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := checkExecutableWritable(target); !errors.Is(err, ErrNotWritable) {
		t.Errorf("read-only dir: got %v, want ErrNotWritable", err)
	}
}

func TestRemoveOldExecutable(t *testing.T) {
	target := filepath.Join(t.TempDir(), appName)
	writeTestFile(t, target, "app")
	if err := removeOldExecutable(target); err != nil {
		t.Errorf("nothing to remove: %v", err)
	}

	writeTestFile(t, oldExecutable(target), "old")
	if err := removeOldExecutable(target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldExecutable(target)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("old executable is still there: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("executable was removed: %v", err)
	}
}
