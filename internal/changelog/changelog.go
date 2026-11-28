// Package changelog reads the release notes in CHANGELOG.md, which follows
// Keep a Changelog.
package changelog

import (
	"regexp"
	"strings"

	"golang.org/x/mod/semver"
)

// Release is one version's section of the changelog.
type Release struct {
	Version string
	// Date is as written in the heading, e.g. "2026-11-28".
	Date string
	// Notes is the section's Markdown, without its heading.
	Notes string
}

var (
	heading = regexp.MustCompile(`^## \[([^\]]+)\](?:\s+-\s+(\S+))?`)
	linkRef = regexp.MustCompile(`^\[[^\]]*\]: `)
)

// Parse returns the released versions in a changelog, in the order they're
// written (newest first). It leaves out the text before the first version,
// the Unreleased section, sections with no notes, and link reference
// definitions.
func Parse(markdown string) []Release {
	var releases []Release
	var current *Release
	var lines []string
	flush := func() {
		if current != nil {
			current.Notes = strings.TrimSpace(strings.Join(lines, "\n"))
			if current.Notes != "" {
				releases = append(releases, *current)
			}
		}
		current, lines = nil, nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			if m := heading.FindStringSubmatch(line); m != nil && semver.IsValid("v"+m[1]) {
				current = &Release{Version: m[1], Date: m[2]}
			}
			continue
		}
		if current != nil && !linkRef.MatchString(line) {
			lines = append(lines, line)
		}
	}
	flush()
	return releases
}

// Newer returns the releases newer than version, in their original order.
func Newer(releases []Release, version string) []Release {
	var newer []Release
	for _, r := range releases {
		if semver.Compare("v"+r.Version, "v"+version) > 0 {
			newer = append(newer, r)
		}
	}
	return newer
}
