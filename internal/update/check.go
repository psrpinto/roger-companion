package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/jedisct1/go-minisign"
)

// ErrNoInfo means there's no update information to read, e.g. while the
// repository is private or before the first release with a manifest.
var ErrNoInfo = errors.New("no update information available")

const (
	maxManifestSize  = 1 << 20
	maxSignatureSize = 4 << 10
)

// DefaultURL is the manifest URL of the latest release of a GitHub repository.
func DefaultURL(repo string) string {
	return "https://github.com/" + repo + "/releases/latest/download/release.json"
}

// Checker finds out whether a newer release exists.
type Checker struct {
	// ManifestURL is where release.json is; its signature is at the same URL
	// plus ".minisig".
	ManifestURL string
	// Keys are the trusted public keys.
	Keys []minisign.PublicKey
	// Current is the running version.
	Current string
	// HTTP is the client to use; nil means http.DefaultClient.
	HTTP *http.Client
}

// Check returns the manifest of a newer release that has a package for this
// platform, or nil if there's none.
func (c *Checker) Check(ctx context.Context) (*Manifest, error) {
	data, err := get(ctx, c.HTTP, c.ManifestURL, maxManifestSize)
	if err != nil {
		return nil, err
	}
	sig, err := get(ctx, c.HTTP, c.ManifestURL+".minisig", maxSignatureSize)
	if err != nil {
		return nil, err
	}
	if err := verify(data, sig, c.Keys); err != nil {
		return nil, err
	}
	m, err := parseManifest(data)
	if err != nil {
		return nil, err
	}
	if !newer(m.Version, c.Current) {
		return nil, nil
	}
	if _, ok := m.Assets[Platform]; !ok {
		return nil, nil
	}
	return m, nil
}

// get reads a small file, refusing anything larger than limit bytes. A 404
// returns ErrNoInfo.
func get(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	resp, err := do(ctx, client, url)
	if se := (*statusError)(nil); errors.As(err, &se) && se.code == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %v", ErrNoInfo, err)
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", url, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is larger than %d bytes", url, limit)
	}
	return data, nil
}

type statusError struct {
	url  string
	code int
}

func (e *statusError) Error() string {
	return fmt.Sprintf("GET %s: %d %s", e.url, e.code, http.StatusText(e.code))
}

// do sends a GET request and returns the response if it's a 200, and a
// *statusError otherwise.
func do(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, &statusError{url, resp.StatusCode}
	}
	return resp, nil
}
