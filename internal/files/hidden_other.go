//go:build !darwin && !windows

package files

import "io/fs"

// hidden says whether the system hides the file at name. Only names starting
// with a dot are hidden on this system, which aren't marked.
func hidden(string, fs.FileInfo) bool {
	return false
}
