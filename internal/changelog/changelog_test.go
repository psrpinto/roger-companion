package changelog

import (
	"reflect"
	"testing"
)

const sample = `# Changelog

All notable changes are documented here.

## [Unreleased]

### Added
- Something not released yet.

## [1.1.0] - 2026-12-01

### Added
- A feature.

### Fixed
- A **bug**.

## [1.0.1] - 2026-11-29

## [1.0.0] - 2026-11-28

- First release.

[1.1.0]: https://example.com/compare/v1.0.1...v1.1.0
[1.0.0]: https://example.com/releases/v1.0.0
`

func TestParse(t *testing.T) {
	want := []Release{
		{Version: "1.1.0", Date: "2026-12-01", Notes: "### Added\n- A feature.\n\n### Fixed\n- A **bug**."},
		{Version: "1.0.0", Date: "2026-11-28", Notes: "- First release."},
	}
	if got := Parse(sample); !reflect.DeepEqual(got, want) {
		t.Errorf("Parse:\n got %q\nwant %q", got, want)
	}
}

func TestParseWithoutReleases(t *testing.T) {
	for _, md := range []string{"", "# Changelog\n\n## [Unreleased]\n\n- Soon.\n"} {
		if got := Parse(md); len(got) != 0 {
			t.Errorf("Parse(%q) = %q, want none", md, got)
		}
	}
}

func TestParseCRLF(t *testing.T) {
	got := Parse("## [1.0.0] - 2026-11-28\r\n\r\n- First.\r\n")
	want := []Release{{Version: "1.0.0", Date: "2026-11-28", Notes: "- First."}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewer(t *testing.T) {
	releases := []Release{{Version: "1.10.0"}, {Version: "1.2.0"}, {Version: "1.2.0-rc.1"}, {Version: "1.1.0"}}
	var got []string
	for _, r := range Newer(releases, "1.1.0") {
		got = append(got, r.Version)
	}
	if want := []string{"1.10.0", "1.2.0", "1.2.0-rc.1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Newer(releases, "1.10.0"); len(got) != 0 {
		t.Errorf("Newer than the newest: %v", got)
	}
}
