package update

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/fynelabs/selfupdate"
	"golang.org/x/sys/unix"
)

// applicationsDir is where the app must be to update itself.
var applicationsDir = "/Applications"

// CurrentInstall returns the running app's bundle.
func CurrentInstall() (*Install, error) {
	exe, err := selfupdate.ExecutableRealPath()
	if err != nil {
		return nil, err
	}
	// The executable is App.app/Contents/MacOS/App.
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Ext(bundle) != ".app" {
		return nil, fmt.Errorf("%s isn't in an app bundle", exe)
	}
	return &Install{Path: bundle}, nil
}

// CanUpdate returns nil if the app can update itself, ErrNotInApplications if
// it must be moved to /Applications first (a translocated app runs from a
// read-only copy elsewhere), and an error wrapping ErrNotWritable if the user
// can't write there.
func (in *Install) CanUpdate() error {
	if !strings.HasPrefix(in.Path, applicationsDir+"/") {
		return ErrNotInApplications
	}
	f, err := os.CreateTemp(filepath.Dir(in.Path), ".write-test-")
	if err != nil {
		return fmt.Errorf("%w: %v", ErrNotWritable, err)
	}
	f.Close()
	return os.Remove(f.Name())
}

// Verify checks that a staged bundle's signature is valid and satisfies the
// installed app's designated requirement, i.e. that it's signed with the
// same certificate. A bundle that fails is discarded.
func (in *Install) Verify(s *Staged) error {
	if err := verifyBundle(s.Path, in.Path); err != nil {
		if errors.Is(err, ErrVerification) {
			removeStaged(s)
		}
		return err
	}
	return nil
}

// Apply replaces the app bundle with a staged update, after verifying it as
// Verify does. The old bundle is kept as a hidden sibling until Cleanup,
// since the running process carries on from it until the app is relaunched.
func (in *Install) Apply(s *Staged) error {
	req, err := designatedRequirement(in.Path)
	if err != nil {
		return err
	}
	next, old := hidden(in.Path, "new"), hidden(in.Path, "old")
	if err := os.RemoveAll(next); err != nil {
		return err
	}
	if err := moveBundle(s.Path, next); err != nil {
		return err
	}
	if err := satisfies(next, req); err != nil {
		os.RemoveAll(next)
		if errors.Is(err, ErrVerification) {
			removeStaged(s)
		}
		return err
	}
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	// Swap atomically, so there's always an app at in.Path.
	if err := unix.RenamexNp(next, in.Path, unix.RENAME_SWAP); err != nil {
		os.RemoveAll(next)
		return fmt.Errorf("swap %s: %w", in.Path, err)
	}
	removeStaged(s)
	// The old bundle is now at next. If it can't be renamed, Cleanup removes
	// it from there.
	_ = os.Rename(next, old)
	return nil
}

// Relaunch opens the installed app as a new instance. The caller then quits.
func (in *Install) Relaunch() error {
	return run("/usr/bin/open", "-n", in.Path)
}

// Cleanup removes what an earlier update left behind. Call it at launch.
func (in *Install) Cleanup() error {
	return errors.Join(os.RemoveAll(hidden(in.Path, "old")), os.RemoveAll(hidden(in.Path, "new")))
}

// MoveToApplications copies the app to /Applications and returns the copy,
// which the caller then relaunches. The original is left in place: a
// translocated app runs from a read-only copy and can't tell where the
// original is. The copy isn't quarantined, so it isn't translocated again.
func (in *Install) MoveToApplications() (*Install, error) {
	dest := filepath.Join(applicationsDir, filepath.Base(in.Path))
	if _, err := os.Lstat(dest); err == nil {
		return nil, fmt.Errorf("%s: %w", dest, fs.ErrExist)
	}
	tmp, err := os.MkdirTemp(applicationsDir, ".move-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	copied := filepath.Join(tmp, filepath.Base(in.Path))
	if err := run("/usr/bin/ditto", in.Path, copied); err != nil {
		return nil, err
	}
	// ditto --noqtn keeps the attribute on plain copies, so remove it.
	if err := run("/usr/bin/xattr", "-dr", "com.apple.quarantine", copied); err != nil {
		return nil, err
	}
	if err := os.Rename(copied, dest); err != nil {
		return nil, err
	}
	return &Install{Path: dest}, nil
}

// moveBundle moves a bundle, copying it when it's on another volume.
func moveBundle(src, dest string) error {
	err := os.Rename(src, dest)
	if errors.Is(err, syscall.EXDEV) {
		return run("/usr/bin/ditto", src, dest)
	}
	return err
}

// verifyBundle checks that the bundle's signature is valid and satisfies the
// designated requirement of the installed bundle.
func verifyBundle(bundle, installed string) error {
	req, err := designatedRequirement(installed)
	if err != nil {
		return err
	}
	return satisfies(bundle, req)
}

// satisfies checks that the bundle's signature is valid and satisfies the
// code requirement req.
func satisfies(bundle, req string) error {
	if err := run("/usr/bin/codesign", "--verify", "--strict", "-R", "="+req, bundle); err != nil {
		return fmt.Errorf("%w: %v", ErrVerification, err)
	}
	return nil
}

// designatedRequirement returns a bundle's designated requirement, e.g.
// `identifier "…" and certificate leaf = H"…"`. An ad-hoc signature's is
// implied and pins the exact build (`cdhash H"…"`), so an ad-hoc signed app
// can't update.
func designatedRequirement(bundle string) (string, error) {
	out, err := exec.Command("/usr/bin/codesign", "-d", "-r-", bundle).Output()
	if err != nil {
		return "", fmt.Errorf("read the signature of %s: %w", bundle, exitError(err))
	}
	for line := range strings.Lines(string(out)) {
		line = strings.TrimPrefix(strings.TrimSpace(line), "# ")
		if req, ok := strings.CutPrefix(line, "designated => "); ok {
			return req, nil
		}
	}
	return "", fmt.Errorf("%s has no designated requirement", bundle)
}

func run(name string, args ...string) error {
	// Output, unlike Run, keeps the error output in the *exec.ExitError.
	if _, err := exec.Command(name, args...).Output(); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(name), exitError(err))
	}
	return nil
}

// exitError adds a failed command's error output to err.
func exitError(err error) error {
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		return fmt.Errorf("%w: %s", err, bytes.TrimSpace(ee.Stderr))
	}
	return err
}
