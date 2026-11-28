# Contributing

## Setup

Install [mise](https://mise.jdx.dev), then run `mise install`.

Run the app with `mise run start`.

## Building

Packages are written to `dist/`.

| Task | Host |
|---|---|
| `mise run package:macos` | macOS only (needs Xcode Command Line Tools) |
| `mise run package:windows` | any, with Docker or Podman |
| `mise run package:linux` | any, with Docker or Podman |
| `mise run package` | all of the above (macOS skipped on other hosts) |

## Releasing

Note user-facing changes under `## [Unreleased]` in `CHANGELOG.md` as you make them.

To release:

1. Rename `## [Unreleased]` to `## [0.1.0] - YYYY-MM-DD`, add a new empty `## [Unreleased]` above it, and commit. Check the notes with `mise run changelog 0.1.0`.
2. From an up-to-date, clean `main`, run `mise run release 0.1.0`. It refuses to run without changelog notes for that version, then tags the commit as `v0.1.0`, pushes the tag and follows the workflow run.

The Release workflow runs the same `package` tasks as above, with `APP_VERSION` set from the tag, and publishes a GitHub Release with the packages, a `SHA256SUMS` file, and the version's changelog section as release notes. To reproduce a release build locally, run `APP_VERSION=0.1.0 mise run package`.
