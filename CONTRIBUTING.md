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

Push a version tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The Release workflow runs the same `package` tasks as above, with `APP_VERSION` set from the tag, and publishes a GitHub Release with the packages and a `SHA256SUMS` file. To reproduce a release build locally, run `APP_VERSION=0.1.0 mise run package`.
