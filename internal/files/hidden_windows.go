package files

import (
	"io/fs"
	"syscall"
)

// hidden says whether Explorer hides the file at name, whose own info is
// info: it has the hidden attribute.
func hidden(_ string, info fs.FileInfo) bool {
	attrs, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attrs.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}
