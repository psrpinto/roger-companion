package update

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// makeBundle writes an app bundle at path, signed ad hoc. Its designated
// requirement is its cdhash, so only an identical copy satisfies it; marker
// makes a bundle that doesn't.
func makeBundle(t *testing.T, path, marker string) {
	t.Helper()
	exe := filepath.Join(path, "Contents", "MacOS", appName)
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	bin, err := os.ReadFile("/usr/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, bin, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>` + appName + `</string>
<key>CFBundleIdentifier</key><string>test.app</string>
<key>Marker</key><string>` + marker + `</string>
</dict></plist>
`
	if err := os.WriteFile(filepath.Join(path, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/usr/bin/codesign", "--force", "--sign", "-", path).CombinedOutput(); err != nil {
		t.Fatalf("codesign: %v: %s", err, out)
	}
}

func copyBundle(t *testing.T, src, dest string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/usr/bin/ditto", src, dest).CombinedOutput(); err != nil {
		t.Fatalf("ditto: %v: %s", err, out)
	}
}

// installed sets up an app in a fake /Applications and an update staged for
// it. With sameSigner false, the update fails its designated requirement.
func installed(t *testing.T, sameSigner bool) (*Install, *Staged) {
	t.Helper()
	dir := t.TempDir()
	applicationsDir = filepath.Join(dir, "Applications")
	t.Cleanup(func() { applicationsDir = "/Applications" })

	in := &Install{Path: filepath.Join(applicationsDir, appName+".app")}
	makeBundle(t, in.Path, "1.0.0")
	s := &Staged{Version: "1.1.0", Path: filepath.Join(dir, "updates", "1.1.0", appName+".app")}
	if sameSigner {
		copyBundle(t, in.Path, s.Path)
	} else {
		makeBundle(t, s.Path, "1.1.0")
	}
	return in, s
}

func sameFile(t *testing.T, a, b os.FileInfo) bool {
	t.Helper()
	return a != nil && b != nil && os.SameFile(a, b)
}

func TestApplySwapsBundles(t *testing.T) {
	in, s := installed(t, true)
	oldInfo, _ := os.Stat(in.Path)
	newInfo, _ := os.Stat(s.Path)

	if err := in.Apply(s); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Stat(in.Path); !sameFile(t, got, newInfo) {
		t.Error("the update isn't at the install path")
	}
	if got, _ := os.Stat(hidden(in.Path, "old")); !sameFile(t, got, oldInfo) {
		t.Error("the old bundle wasn't kept")
	}
	if _, err := os.Stat(filepath.Dir(s.Path)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("staged update wasn't removed: %v", err)
	}

	if err := in.Cleanup(); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(applicationsDir)
	if len(entries) != 1 {
		t.Errorf("Applications has %d entries after Cleanup, want only the app", len(entries))
	}
}

func TestApplyRejectsOtherSigner(t *testing.T) {
	in, s := installed(t, false)
	oldInfo, _ := os.Stat(in.Path)

	if err := in.Apply(s); !errors.Is(err, ErrVerification) {
		t.Fatalf("got %v, want ErrVerification", err)
	}
	if got, _ := os.Stat(in.Path); !sameFile(t, got, oldInfo) {
		t.Error("the installed app was replaced")
	}
	if entries, _ := os.ReadDir(applicationsDir); len(entries) != 1 {
		t.Errorf("Applications has %d entries, want only the app", len(entries))
	}
	if _, err := os.Stat(filepath.Dir(s.Path)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("rejected update wasn't discarded: %v", err)
	}
}

func TestVerify(t *testing.T) {
	in, s := installed(t, true)
	if err := in.Verify(s); err != nil {
		t.Errorf("same signer: %v", err)
	}

	// Modified after signing.
	if err := os.WriteFile(filepath.Join(s.Path, "Contents", "Resources.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := in.Verify(s); !errors.Is(err, ErrVerification) {
		t.Errorf("tampered: got %v, want ErrVerification", err)
	}
	if _, err := os.Stat(filepath.Dir(s.Path)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("rejected update wasn't discarded: %v", err)
	}

	in, s = installed(t, false)
	if err := in.Verify(s); !errors.Is(err, ErrVerification) {
		t.Errorf("other signer: got %v, want ErrVerification", err)
	}
}

func TestCanUpdate(t *testing.T) {
	in, _ := installed(t, true)
	if err := in.CanUpdate(); err != nil {
		t.Errorf("in Applications: %v", err)
	}
	if entries, _ := os.ReadDir(applicationsDir); len(entries) != 1 {
		t.Errorf("check left %d entries, want only the app", len(entries))
	}

	elsewhere := &Install{Path: filepath.Join(t.TempDir(), "AppTranslocation", "x", "d", appName+".app")}
	if err := elsewhere.CanUpdate(); !errors.Is(err, ErrNotInApplications) {
		t.Errorf("outside Applications: got %v, want ErrNotInApplications", err)
	}

	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	if err := os.Chmod(applicationsDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(applicationsDir, 0o755) })
	if err := in.CanUpdate(); !errors.Is(err, ErrNotWritable) {
		t.Errorf("read-only Applications: got %v, want ErrNotWritable", err)
	}
}

func TestMoveToApplications(t *testing.T) {
	applicationsDir = filepath.Join(t.TempDir(), "Applications")
	t.Cleanup(func() { applicationsDir = "/Applications" })
	if err := os.Mkdir(applicationsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := &Install{Path: filepath.Join(t.TempDir(), appName+".app")}
	makeBundle(t, src.Path, "1.0.0")
	if err := exec.Command("/usr/bin/xattr", "-w", "com.apple.quarantine", "0081;00000000;Test;", src.Path).Run(); err != nil {
		t.Fatal(err)
	}

	moved, err := src.MoveToApplications()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(applicationsDir, appName+".app"); moved.Path != want {
		t.Errorf("moved to %s, want %s", moved.Path, want)
	}
	if err := verifyBundle(moved.Path, src.Path); err != nil {
		t.Errorf("the copy doesn't verify: %v", err)
	}
	if err := exec.Command("/usr/bin/xattr", "-p", "com.apple.quarantine", moved.Path).Run(); err == nil {
		t.Error("the copy is quarantined")
	}
	if entries, _ := os.ReadDir(applicationsDir); len(entries) != 1 {
		t.Errorf("Applications has %d entries, want only the app", len(entries))
	}

	if _, err := src.MoveToApplications(); !errors.Is(err, fs.ErrExist) {
		t.Errorf("second move: got %v, want fs.ErrExist", err)
	}
}
