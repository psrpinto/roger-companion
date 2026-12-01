package files

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// local is this device's files.
type local struct{}

// Local returns this device's files. It starts in the user's home folder.
func Local() FS {
	return local{}
}

func (local) Home() (string, error) {
	return os.UserHomeDir()
}

func (l local) ReadDir(dir string) ([]Entry, error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(list))
	for _, d := range list {
		info, err := d.Info()
		if err != nil {
			// It was removed since.
			continue
		}
		entries = append(entries, l.entry(filepath.Join(dir, d.Name()), info))
	}
	return entries, nil
}

// entry describes the file at name, whose own info is info.
func (local) entry(name string, info fs.FileInfo) Entry {
	e := Entry{Name: info.Name(), Mode: info.Mode(), Size: info.Size(), Modified: info.ModTime()}
	if info.Mode()&fs.ModeSymlink != 0 {
		e.Link = true
		if target, err := os.Stat(name); err == nil {
			e.Mode, e.Size, e.Modified = target.Mode(), target.Size(), target.ModTime()
		}
	}
	return e
}

func (l local) Stat(name string) (Entry, error) {
	info, err := os.Lstat(name)
	if err != nil {
		return Entry{}, err
	}
	return l.entry(name, info), nil
}

func (local) Open(name string) (io.ReadCloser, error) {
	return os.Open(name)
}

func (local) Create(name string) (io.WriteCloser, error) {
	return os.Create(name)
}

func (local) Mkdir(name string) error {
	return os.Mkdir(name, 0o755)
}

func (local) Rename(from, to string) error {
	// os.Rename replaces files on most systems.
	if _, err := os.Lstat(to); err == nil {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: fs.ErrExist}
	}
	return os.Rename(from, to)
}

func (local) RemoveAll(name string) error {
	return os.RemoveAll(name)
}

func (local) Chtimes(name string, modified time.Time) error {
	return os.Chtimes(name, time.Time{}, modified)
}

func (local) Join(dir, name string) string {
	return filepath.Join(dir, name)
}

func (local) Parent(name string) string {
	return filepath.Dir(name)
}

func (local) Base(name string) string {
	return filepath.Base(name)
}

func (local) Clean(path string) (string, bool) {
	return filepath.Clean(path), filepath.IsAbs(path)
}
