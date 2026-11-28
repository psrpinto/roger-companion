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

From an up-to-date, clean `main`, run `mise run release 0.1.0`. It tags the commit as `v0.1.0` and pushes the tag.

The Release workflow runs the same `package` tasks as above, with `APP_VERSION` set from the tag, and publishes a GitHub Release with the packages and a `SHA256SUMS` file. To reproduce a release build locally, run `APP_VERSION=0.1.0 mise run package`.
