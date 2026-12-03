package files

import (
	"context"
	"io"
	"time"
)

// Progress is how far a copy has got.
type Progress struct {
	// Counting is set while the copy is still finding what to copy: Files
	// and Bytes are what it has found so far.
	Counting         bool
	Files, FilesDone int
	Bytes, BytesDone int64
}

// every is how often Copy reports progress at most, but when it has
// counted what to copy and when it's done.
const every = 100 * time.Millisecond

// item is a file or folder Copy copies.
type item struct {
	from, to string
	entry    Entry
}

// Copy copies from, files and folders in src, into the folder dir in dst,
// under the same names, until ctx is done. A folder is copied with
// everything in it, merged into a folder of the same name in dir, if there's
// one; files with the same names are replaced. Links to folders inside it
// are skipped, so a link can't make the copy endless, and so are files that
// aren't regular files, such as devices. Modification times are kept.
//
// It calls progress every 100 ms at most while it counts what to copy and
// while it copies, once it has counted, and once it's done. A file it fails
// to finish is removed.
func Copy(ctx context.Context, src FS, from []string, dst FS, dir string, progress func(Progress)) error {
	c := &copier{ctx: ctx, src: src, dst: dst, progress: progress, last: time.Now()}
	c.p.Counting = true
	for _, f := range from {
		top, err := src.Stat(f)
		if err != nil {
			return err
		}
		if err := c.walk(f, dst.Join(dir, src.Base(f)), top); err != nil {
			return err
		}
	}
	c.p.Counting = false
	c.report(true)
	for _, it := range c.items {
		if err := ctx.Err(); err != nil {
			return err
		}
		if it.entry.Dir() {
			if err := mkdir(dst, it.to); err != nil {
				return err
			}
			continue
		}
		err := copyFile(ctx, src, it.from, dst, it.to, it.entry.Size, func(n int64) {
			c.p.BytesDone += n
			c.report(false)
		})
		if err != nil {
			return err
		}
		c.p.FilesDone++
		c.report(false)
	}
	// Folders get their times last, since copying into them changes them.
	for i := len(c.items) - 1; i >= 0; i-- {
		// Some places can't keep times, which isn't worth failing for.
		_ = dst.Chtimes(c.items[i].to, c.items[i].entry.Modified)
	}
	c.report(true)
	return nil
}

// copier is a copy Copy makes.
type copier struct {
	ctx      context.Context
	src, dst FS
	items    []item
	p        Progress
	progress func(Progress)
	// last is when progress was last reported.
	last time.Time
}

// report reports the progress, if it's been reported more than every ago,
// or if now is set.
func (c *copier) report(now bool) {
	if now || time.Since(c.last) >= every {
		c.last = time.Now()
		c.progress(c.p)
	}
}

// walk adds from, described by e, to the items, with everything in it if
// it's a folder, to be copied to to, and counts its files.
func (c *copier) walk(from, to string, e Entry) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	if !e.Dir() {
		if e.Mode.IsRegular() {
			c.items = append(c.items, item{from: from, to: to, entry: e})
			c.p.Files++
			c.p.Bytes += e.Size
			c.report(false)
		}
		return nil
	}
	c.items = append(c.items, item{from: from, to: to, entry: e})
	entries, err := c.src.ReadDir(from)
	if err != nil {
		return err
	}
	for _, child := range entries {
		if child.Link && child.Dir() {
			continue
		}
		if err := c.walk(c.src.Join(from, child.Name), c.dst.Join(to, child.Name), child); err != nil {
			return err
		}
	}
	return nil
}

// mkdir creates the folder name in f, unless there's one already.
func mkdir(f FS, name string) error {
	if e, err := f.Stat(name); err == nil && e.Dir() {
		return nil
	}
	return f.Mkdir(name)
}

// copyFile copies the file from, size bytes long, in src to to in dst, and
// calls count with the bytes it copies. It removes to if it doesn't finish.
func copyFile(ctx context.Context, src FS, from string, dst FS, to string, size int64, count func(int64)) (err error) {
	r, err := src.Open(from)
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := dst.Create(to)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = dst.RemoveAll(to)
		}
	}()
	// io.Copy uses the MPC's file's WriteTo or ReadFrom, which send several
	// requests at once, and so are much faster than plain reads and writes.
	_, err = io.Copy(&counter{ctx: ctx, w: w, size: size, count: count}, r)
	return err
}

// counter writes to w, and counts what it writes, until ctx is done.
type counter struct {
	ctx   context.Context
	w     io.Writer
	size  int64
	count func(int64)
}

func (c *counter) Write(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := c.w.Write(p)
	c.count(int64(n))
	return n, err
}

// ReadFrom lets w read from r itself, if it can, and counts what it reads.
func (c *counter) ReadFrom(r io.Reader) (int64, error) {
	cr := &countingReader{ctx: c.ctx, r: r, size: c.size, count: c.count}
	if rf, ok := c.w.(io.ReaderFrom); ok {
		return rf.ReadFrom(cr)
	}
	return io.Copy(struct{ io.Writer }{c.w}, cr)
}

// countingReader reads from r, and counts what it reads, until ctx is done.
type countingReader struct {
	ctx   context.Context
	r     io.Reader
	size  int64
	count func(int64)
}

func (r *countingReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.r.Read(p)
	r.count(int64(n))
	return n, err
}

// Size is the size of the file being read, which tells the MPC's file how
// many requests to send at once.
func (r *countingReader) Size() int64 {
	return r.size
}
