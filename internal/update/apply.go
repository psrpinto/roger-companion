package update

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/fynelabs/selfupdate"
)

// ErrNotWritable means the app is installed somewhere the user can't write, so
// it can't update itself.
var ErrNotWritable = errors.New("the install location isn't writable")

// Install is the running app's installation: its executable on Windows and
// Linux, its app bundle on macOS.
type Install struct {
	Path string
}

// removeStaged removes a staged update after it's applied. A failure is
// harmless: the next check removes it.
func removeStaged(s *Staged) {
	_ = os.RemoveAll(filepath.Dir(s.Path))
}

// replaceExecutable replaces the executable at target with the one at src.
// On Windows, which can't delete a running executable, the old one is left
// hidden at oldExecutable(target).
func replaceExecutable(target, src string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	err = selfupdate.Apply(f, selfupdate.Options{TargetPath: target})
	if rerr := selfupdate.RollbackError(err); rerr != nil {
		return fmt.Errorf("%w; restoring %s also failed: %v", err, target, rerr)
	}
	return err
}

// checkExecutableWritable returns an error wrapping ErrNotWritable if the
// executable at target can't be replaced.
func checkExecutableWritable(target string) error {
	opts := selfupdate.Options{TargetPath: target, TargetMode: 0o755}
	if err := opts.CheckPermissions(); err != nil {
		return fmt.Errorf("%w: %v", ErrNotWritable, err)
	}
	return nil
}

// oldExecutable is where selfupdate moves the executable it replaces.
func oldExecutable(target string) string {
	return filepath.Join(filepath.Dir(target), "."+filepath.Base(target)+".old")
}

// removeOldExecutable removes the executable an earlier update replaced, if
// it's still there. selfupdate itself only removes it on the next update.
func removeOldExecutable(target string) error {
	err := os.Remove(oldExecutable(target))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// startExecutable starts the executable at target with this process's
// arguments.
func startExecutable(target string) error {
	cmd := exec.Command(target, os.Args[1:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
