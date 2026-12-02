package files

import (
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Drive is a drive plugged into the MPC, such as a USB drive.
type Drive struct {
	// Name is the drive's label, which names the folder it's mounted at.
	Name string
	Path string
}

// mounts is the MPC's mount table.
const mounts = "/proc/mounts"

// Drives returns the drives plugged into the MPC whose files f is, by name.
// The MPC mounts them at /media/<label>, next to its own storage.
func Drives(f FS) ([]Drive, error) {
	r, err := f.Open(mounts)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return parseDrives(string(b)), nil
}

// parseDrives returns the drives in table, a mount table, by name: what's
// mounted right under /media, but for the MPC's own storage, whose names
// start with az01- (internal storage) or acvs- (factory content).
func parseDrives(table string) []Drive {
	var drives []Drive
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		dir := unescape(fields[1])
		name := path.Base(dir)
		if path.Dir(dir) != "/media" || strings.HasPrefix(name, "az01-") || strings.HasPrefix(name, "acvs-") {
			continue
		}
		if !slices.ContainsFunc(drives, func(d Drive) bool { return d.Path == dir }) {
			drives = append(drives, Drive{Name: name, Path: dir})
		}
	}
	slices.SortFunc(drives, func(a, b Drive) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return drives
}

// unescape undoes the mount table's octal escapes, such as \040 for a space.
func unescape(field string) string {
	var b strings.Builder
	for i := 0; i < len(field); i++ {
		if field[i] == '\\' && i+4 <= len(field) {
			if n, err := strconv.ParseUint(field[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(field[i])
	}
	return b.String()
}
