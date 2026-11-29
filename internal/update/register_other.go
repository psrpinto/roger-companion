//go:build !windows

package update

// RecordVersion is only needed on Windows, where the installer registers the
// app's version.
func (in *Install) RecordVersion(id, version string) error {
	return nil
}
