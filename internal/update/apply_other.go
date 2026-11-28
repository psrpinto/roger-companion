//go:build !darwin

package update

import (
	"errors"
	"os"
	"os/exec"

	"github.com/fynelabs/selfupdate"
)

// CurrentInstall returns the running app's installation.
func CurrentInstall() (*Install, error) {
	p, err := selfupdate.ExecutableRealPath()
	if err != nil {
		return nil, err
	}
	return &Install{Path: p}, nil
}

// CanUpdate returns nil if the app can update itself, and an error wrapping
// ErrNotWritable otherwise.
func (in *Install) CanUpdate() error {
	return checkExecutableWritable(in.Path)
}

// Verify checks a staged update before it's offered. The signed manifest
// already covers everything here, so there's nothing more to check.
func (in *Install) Verify(*Staged) error {
	return nil
}

// MoveToApplications is only needed on macOS.
func (in *Install) MoveToApplications() (*Install, error) {
	return nil, errors.ErrUnsupported
}

// Apply replaces the app with a staged update. The running process carries on
// with the old version until the app is relaunched.
func (in *Install) Apply(s *Staged) error {
	if err := replaceExecutable(in.Path, s.Path); err != nil {
		return err
	}
	removeStaged(s)
	return nil
}

// Relaunch starts the installed app. The caller then quits.
func (in *Install) Relaunch() error {
	return startExecutable(in.Path)
}

// Cleanup removes what an earlier update left behind. Call it at launch.
func (in *Install) Cleanup() error {
	return removeOldExecutable(in.Path)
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
