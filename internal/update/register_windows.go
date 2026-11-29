package update

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// uninstallKey is where Windows lists installed apps, under HKEY_CURRENT_USER
// for per-user installs.
const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\`

// RecordVersion sets the version in the uninstall entry that the installer
// wrote for app id, so Windows shows the version the app updated itself to.
// It does nothing if the app wasn't installed with the installer, or this
// copy isn't the installed one.
func (in *Install) RecordVersion(id, version string) error {
	return recordVersion(uninstallKey+id, filepath.Dir(in.Path), version)
}

func recordVersion(key, dir, version string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer k.Close()

	location, _, err := k.GetStringValue("InstallLocation")
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Clean(location), filepath.Clean(dir)) {
		return nil
	}
	if current, _, err := k.GetStringValue("DisplayVersion"); err == nil && current == version {
		return nil
	}
	return k.SetStringValue("DisplayVersion", version)
}
