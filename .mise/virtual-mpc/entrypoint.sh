#!/bin/sh
set -eu

# The user storage, wherever this model mounts it, holds plugin content.
for dir in /sdcard /storage /nvme; do
  if grep -q " $dir " /proc/mounts; then
    mkdir -p "$dir/Synths"
  fi
done

# The Developer Panel is on.
/usr/sbin/sshd
exec sleep infinity
