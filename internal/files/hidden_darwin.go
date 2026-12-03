package files

import (
	"io/fs"
	"syscall"

	"golang.org/x/sys/unix"
)

// hidden says whether Finder hides the file at name, whose own info is info:
// it has the hidden flag, as /bin, /usr and the like do. /Volumes has it too,
// but stays shown: it's the way to the drives, which Finder lists in its
// sidebar instead.
func hidden(name string, info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Flags&unix.UF_HIDDEN != 0 && name != "/Volumes"
}
