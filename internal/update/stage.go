package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ulikunitz/xz"
)

// Staged is a downloaded and verified update, ready to apply.
type Staged struct {
	Version  string
	NotesURL string
	// Changelog is the release's CHANGELOG.md (see Manifest.Changelog).
	Changelog string
	// Path is the new executable (Windows, Linux) or app bundle (macOS).
	Path string
}

// manifestFile is the manifest kept next to a staged update, so a later
// launch can find the update without checking again.
const manifestFile = "release.json"

// Stage downloads this platform's package of release m into dir, checks its
// size and SHA-256 against the manifest, and extracts the executable or app
// bundle named after appName. dir holds a single staged version: staging one
// removes the others. A version that's already staged isn't downloaded again.
func Stage(ctx context.Context, client *http.Client, m *Manifest, dir, appName string) (*Staged, error) {
	asset, archive, extract, payload, err := pkg(m, appName)
	if err != nil {
		return nil, err
	}

	final := filepath.Join(dir, m.Version)
	staged := &Staged{Version: m.Version, NotesURL: m.NotesURL, Changelog: m.Changelog, Path: filepath.Join(final, payload)}
	if _, err := os.Stat(staged.Path); err == nil {
		if err := writeManifest(final, m); err != nil {
			return nil, err
		}
		return staged, removeOthers(dir, m.Version)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(dir, ".staging-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp) // a no-op once it's renamed to final

	archivePath := filepath.Join(tmp, archive)
	if err := download(ctx, client, asset, archivePath); err != nil {
		return nil, err
	}
	if err := extract(archivePath, tmp); err != nil {
		return nil, fmt.Errorf("extract %s: %w", archive, err)
	}
	if _, err := os.Stat(filepath.Join(tmp, payload)); err != nil {
		return nil, fmt.Errorf("%s has no %s", archive, payload)
	}
	if err := os.Remove(archivePath); err != nil {
		return nil, err
	}
	if err := writeManifest(tmp, m); err != nil {
		return nil, err
	}

	if err := removeOthers(dir, filepath.Base(tmp)); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, final); err != nil {
		return nil, err
	}
	return staged, nil
}

// findStaged returns the update a check staged in dir earlier, or nil if
// there's none newer than current.
func findStaged(dir, appName, current string) *Staged {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name(), manifestFile))
		if err != nil {
			continue
		}
		m, err := parseManifest(data)
		if err != nil || m.Version != e.Name() || !newer(m.Version, current) {
			continue
		}
		_, _, _, payload, err := pkg(m, appName)
		if err != nil {
			continue
		}
		s := &Staged{Version: m.Version, NotesURL: m.NotesURL, Changelog: m.Changelog, Path: filepath.Join(dir, e.Name(), payload)}
		if _, err := os.Stat(s.Path); err == nil {
			return s
		}
	}
	return nil
}

// pkg returns this platform's package in m, its file name, how to extract
// it, and the name of the executable or app bundle it holds.
func pkg(m *Manifest, appName string) (asset Asset, archive string, extract func(archive, dir string) error, payload string, err error) {
	asset, ok := m.Assets[Platform]
	if !ok {
		return asset, "", nil, "", fmt.Errorf("release %s has no package for %s", m.Version, Platform)
	}
	u, err := url.Parse(asset.URL)
	if err != nil {
		return asset, "", nil, "", fmt.Errorf("package URL: %w", err)
	}
	archive = path.Base(u.Path)
	extract, payload, err = extractor(archive, appName)
	return asset, archive, extract, payload, err
}

func writeManifest(dir string, m *Manifest) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, manifestFile), data, 0o644)
}

// removeOthers removes everything in dir except keep.
func removeOthers(dir, keep string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() != keep {
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// download writes the asset to dest, checking its size and SHA-256.
func download(ctx context.Context, client *http.Client, asset Asset, dest string) error {
	resp, err := do(ctx, client, asset.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, asset.Size+1))
	if err != nil {
		return fmt.Errorf("download %s: %w", asset.URL, err)
	}
	if n != asset.Size {
		return fmt.Errorf("%w: %s is %d bytes, expected %d", ErrVerification, asset.URL, n, asset.Size)
	}
	if sum := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(sum, asset.SHA256) {
		return fmt.Errorf("%w: %s has SHA-256 %s, expected %s", ErrVerification, asset.URL, sum, asset.SHA256)
	}
	return f.Close()
}

// extractor returns the function that extracts the payload from an archive
// into a directory, and the payload's path in that directory.
func extractor(archive, appName string) (func(archive, dir string) error, string, error) {
	switch {
	case strings.HasSuffix(archive, ".zip"):
		exe := appName + ".exe"
		return func(a, d string) error { return extractZipFile(a, d, exe) }, exe, nil
	case strings.HasSuffix(archive, ".tar.xz"):
		return func(a, d string) error { return extractTarFile(a, d, xzReader, appName) }, appName, nil
	case strings.HasSuffix(archive, ".tar.gz"):
		bundle := appName + ".app"
		return func(a, d string) error { return extractTarTree(a, d, gzipReader, bundle) }, bundle, nil
	default:
		return nil, "", fmt.Errorf("unknown package format: %s", archive)
	}
}

func xzReader(r io.Reader) (io.Reader, error) {
	return xz.NewReader(bufio.NewReader(r))
}

func gzipReader(r io.Reader) (io.Reader, error) {
	return gzip.NewReader(r)
}

// extractZipFile extracts the top-level file name from a zip archive.
func extractZipFile(archive, dir, name string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("%s isn't a regular file", f.Name)
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		return writeFile(filepath.Join(dir, name), r, 0o755)
	}
	return nil
}

// extractTarFile extracts the executable bin/name (at any depth, e.g.
// usr/local/bin/name) from a tar archive.
func extractTarFile(archive, dir string, decompress func(io.Reader) (io.Reader, error), name string) error {
	return walkTar(archive, decompress, func(p string, hdr *tar.Header, r io.Reader) error {
		if path.Base(p) != name || path.Base(path.Dir(p)) != "bin" {
			return nil
		}
		if hdr.Typeflag != tar.TypeReg {
			return fmt.Errorf("%s isn't a regular file", p)
		}
		return writeFile(filepath.Join(dir, name), r, 0o755)
	})
}

// extractTarTree extracts the top-level directory root from a tar archive,
// keeping file modes. Only regular files and directories are allowed in it.
func extractTarTree(archive, dir string, decompress func(io.Reader) (io.Reader, error), root string) error {
	return walkTar(archive, decompress, func(p string, hdr *tar.Header, r io.Reader) error {
		if p != root && !strings.HasPrefix(p, root+"/") {
			return nil
		}
		dest := filepath.Join(dir, filepath.FromSlash(p))
		mode := hdr.FileInfo().Mode().Perm()
		switch hdr.Typeflag {
		case tar.TypeDir:
			return os.MkdirAll(dest, 0o755)
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			return writeFile(dest, r, mode)
		default:
			return fmt.Errorf("%s: unsupported entry type %q", p, hdr.Typeflag)
		}
	})
}

// walkTar calls fn for each entry of a tar archive, with its cleaned,
// slash-separated path. Paths that would leave the destination are refused.
func walkTar(archive string, decompress func(io.Reader) (io.Reader, error), fn func(p string, hdr *tar.Header, r io.Reader) error) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	dr, err := decompress(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(dr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		p := path.Clean(strings.TrimPrefix(hdr.Name, "./"))
		if p == "." {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(p)) {
			return fmt.Errorf("unsafe path %q", hdr.Name)
		}
		if err := fn(p, hdr, tr); err != nil {
			return err
		}
	}
}

func writeFile(dest string, r io.Reader, mode fs.FileMode) error {
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
