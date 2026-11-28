// Package update finds, downloads and stages new releases. It never imports
// Fyne: it reports results through callbacks, and the UI applies them.
package update

import (
	"encoding/json"
	"fmt"
	"runtime"
	"time"

	"golang.org/x/mod/semver"
)

// Manifest describes a release. It's the release.json written by the
// release:manifest task.
type Manifest struct {
	Version  string    `json:"version"`
	PubDate  time.Time `json:"pub_date"`
	NotesURL string    `json:"notes_url"`
	// Changelog is CHANGELOG.md as of this release, so the app can show the
	// notes of every version newer than the installed one.
	Changelog string           `json:"changelog,omitempty"`
	Assets    map[string]Asset `json:"assets"`
}

// Asset is the package a platform updates from.
type Asset struct {
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Platform is the key of this platform's asset in a manifest, e.g. "darwin-arm64".
var Platform = runtime.GOOS + "-" + runtime.GOARCH

func parseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if !semver.IsValid("v" + m.Version) {
		return nil, fmt.Errorf("manifest has an invalid version %q", m.Version)
	}
	return &m, nil
}

// newer reports whether version a is newer than version b. Both are X.Y.Z,
// optionally with a prerelease suffix.
func newer(a, b string) bool {
	return semver.Compare("v"+a, "v"+b) > 0
}
