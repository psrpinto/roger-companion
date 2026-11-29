#!/bin/sh
set -eu

# Turns each /out/<APP_NAME>-windows-<arch>.zip into an installer next to it,
# owned by the host user (HOST_UID, HOST_GID).
for arch in amd64 arm64; do
  tmp=$(mktemp -d)
  unzip -q "/out/$APP_NAME-windows-$arch.zip" -d "$tmp"
  setup="/out/$APP_NAME-windows-$arch-setup.exe"
  makensis -V2 -INPUTCHARSET UTF8 \
    -DAPP_NAME="$APP_NAME" -DAPP_ID="$APP_ID" -DAPP_VERSION="$APP_VERSION" -DAPP_REPO="$APP_REPO" \
    -DEXE="$tmp/$APP_NAME.exe" -DOUTFILE="$setup" \
    /installer.nsi
  chown "$HOST_UID:$HOST_GID" "$setup"
  rm -rf "$tmp"
done
