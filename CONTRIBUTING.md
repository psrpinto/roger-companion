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

### macOS signing

`package:macos` signs Roger.app with the self-signed "Roger Code Signing" certificate (`MACOS_CERT_P12_BASE64`, with `MACOS_CERT_PASSWORD`) when it's in a keychain, and ad hoc otherwise. The Release workflow imports it. The certificate isn't from Apple, so it doesn't remove the first-launch "Open Anyway" step. It gives Roger a stable identity, so macOS keeps the permissions users granted across updates. Never replace it casually: a new certificate is a new identity, and every user would have to grant permissions again.

To sign local builds too, import it into your login keychain:

```sh
fnox get MACOS_CERT_P12_BASE64 | base64 --decode > roger-signing.p12
security import roger-signing.p12 -P "$(fnox get MACOS_CERT_PASSWORD)" -T /usr/bin/codesign
rm roger-signing.p12
```

## Releasing

Note user-facing changes under `## [Unreleased]` in `CHANGELOG.md` as you make them.

To release:

1. Run `mise run changelog 0.1.0`. It moves the Unreleased notes into a `## [0.1.0] - <today>` section, prints them, and asks whether to commit `CHANGELOG.md`.
2. From an up-to-date, clean `main`, run `mise run release 0.1.0`. It refuses to run without changelog notes for that version, then tags the commit as `v0.1.0`, pushes the tag and follows the workflow run.

The Release workflow runs the same `package` tasks as above, with `APP_VERSION` set from the tag, and publishes a GitHub Release with the packages, a `SHA256SUMS` file, and the version's changelog section as release notes. To reproduce a release build locally, run `APP_VERSION=0.1.0 mise run package`.

### Update signing key

Releases are signed with the [minisign](https://jedisct1.github.io/minisign/) key `UPDATE_SIGNING_KEY`, whose public key is `minisign.pub`. If the secret key is lost, installed copies can no longer update.

To rotate it:

1. Generate a key and store it, then delete the secret key file:
   ```sh
   minisign -G -W -p minisign.next.pub -s new.key
   fnox set UPDATE_SIGNING_KEY_NEXT --from-file new.key
   rm new.key
   ```
2. Release, so installed copies trust the new key too. Copies that skip this release can't verify releases signed with the new key, so wait until most users have it.
3. Switch to the new key:
   ```sh
   fnox get UPDATE_SIGNING_KEY_NEXT | fnox set UPDATE_SIGNING_KEY
   fnox remove UPDATE_SIGNING_KEY_NEXT
   mv minisign.next.pub minisign.pub
   ```

## Secrets

Secrets are encrypted with [age](https://age-encryption.org) in `fnox.toml` and read with [fnox](https://fnox.jdx.dev) (e.g. `fnox get MACOS_CERT_PASSWORD`). Anyone whose public key is in `recipients` can decrypt them with their private key at `.mise/age.txt` (gitignored). CI has its own key, in the `FNOX_AGE_KEY` repository secret.

To give someone access, have them run `age-keygen -o .mise/age.txt`, add the public key it prints to `recipients`, and run `fnox reencrypt -p age`. To replace the CI key, do the same with a new key, remove the old one from `recipients`, and store the new private key with `gh secret set FNOX_AGE_KEY < key.txt`.

Keep a backup of your own age key. If every maintainer key is lost, the secrets are gone.
