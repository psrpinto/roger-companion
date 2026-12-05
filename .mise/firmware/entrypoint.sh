#!/bin/bash
set -euo pipefail

# Usage: info|list|extract <image>. The image is /in/<name>, read-only; extract
# writes the root filesystem to /out and, for AZ0x, the boot partition to
# /out-boot, owned by the host user (HOST_UID, HOST_GID).
#
# Two formats: Gen 1 MPCs' images start with AZ01 and are read with mpcimg2.
# Gen 2's (MPC Live III, XL, One G2, Key 37 G2) start with AZ0x, which mpcimg2
# doesn't know, and are read here. Layout of AZ0x, little-endian, as far as
# it's understood:
#   0x0C u32  offset of a string table of NUL-terminated strings; the other
#             string fields are offsets into it
#   0x14 u32  offset of the model table: per model, u32 USB ID, u32 name
#   0x18 u32  offset of the partition table: per partition, 64 bytes: tag
#             (BOOT, PART, PARR), u32 flags, u64 offset, u64 size, u32 name,
#             u32 models (a bit per model in the model table; 0 for all),
#             SHA-256 of the data
#   0x24 u16  number of models; 0x26 u16 number of partitions
#   0x28 u32  number of signatures; 0x2C u32 their offset: per signature, u32
#             key name, u32 0, 256 bytes (RSA-2048, by its size)
#   0x30 u32  version; 0x34 u32 title
# Each partition's data is an XZ stream; rootfs is ext4.
action=$1
image=$2

work=$(mktemp -d)
magic=$(head -c 4 "$image")
case "$magic" in
  AZ01 | AZ0x) ;;
  *)
    echo "error: not an MPC update image (it starts with \"$magic\", not AZ01 or AZ0x)" >&2
    exit 1
    ;;
esac

u16() { od -An -tu2 --endian=little -j "$1" -N 2 "$image" | tr -d ' '; }
u32() { od -An -tu4 --endian=little -j "$1" -N 4 "$image" | tr -d ' '; }
u64() { od -An -tu8 --endian=little -j "$1" -N 8 "$image" | tr -d ' '; }
hex() { od -An -tx1 -v -j "$1" -N "$2" "$image" | tr -d ' \n'; }
bytes() { dd if="$image" iflag=skip_bytes,count_bytes bs=1M skip="$1" count="$2" status=none; }
strings_at=0
str() { bytes $((strings_at + $1)) 256 | tr '\0' '\n' | sed -n 1p; }

if [[ $magic == AZ0x ]]; then
  strings_at=$(u32 0x0C)
  models_at=$(u32 0x14)
  parts_at=$(u32 0x18)
  nmodels=$(u16 0x24)
  nparts=$(u16 0x26)
fi

# Prints the AZ0x header.
az0x_info() {
  echo "Format     : AZ0x"
  echo "Version    : $(str "$(u32 0x30)")"
  echo "Title      : $(str "$(u32 0x34)")"
  echo "Models     :"
  for ((i = 0; i < nmodels; i++)); do
    local e=$((models_at + i * 8))
    printf '  %-6s USB ID 0x%08x\n' "$(str "$(u32 $((e + 4)))")" "$(u32 "$e")"
  done
  echo "Partitions :"
  for ((i = 0; i < nparts; i++)); do
    local e=$((parts_at + i * 64)) name models mask j
    name=$(str "$(u32 $((e + 24)))")
    mask=$(u32 $((e + 28)))
    models=all
    if ((mask)); then
      models=
      for ((j = 0; j < nmodels; j++)); do
        ((mask & (1 << j))) && models+="${models:+,}$(str "$(u32 $((models_at + j * 8 + 4)))")"
      done
    fi
    printf '  %s %-8s %10d bytes at 0x%08x, models %s\n    sha256 %s\n' \
      "$(bytes "$e" 4)" "${name:--}" "$(u64 $((e + 16)))" "$(u64 $((e + 8)))" "$models" "$(hex $((e + 32)) 32)"
  done
  echo "Signatures :"
  local n at
  n=$(u32 0x28)
  at=$(u32 0x2C)
  for ((i = 0; i < n; i++)); do
    echo "  key $(str "$(u32 $((at + i * 264)))")"
  done
}

# Writes the AZ0x partition named $1, unpacked, to $2, after checking its
# SHA-256.
az0x_partition() {
  for ((i = 0; i < nparts; i++)); do
    local e=$((parts_at + i * 64)) off size
    [[ $(str "$(u32 $((e + 24)))") == "$1" ]] || continue
    off=$(u64 $((e + 8)))
    size=$(u64 $((e + 16)))
    bytes "$off" "$size" >"$work/$1.xz"
    if [[ $(sha256sum <"$work/$1.xz" | cut -c1-64) != "$(hex $((e + 32)) 32)" ]]; then
      echo "error: the $1 partition doesn't match its checksum; the image is damaged" >&2
      exit 1
    fi
    xz -dc "$work/$1.xz" >"$2"
    rm "$work/$1.xz"
    return
  done
  echo "error: the image has no $1 partition" >&2
  exit 1
}

# debugfs rdump of the ext4 $1 into the folder $2. As root, it keeps owners,
# modes and times. It prints its version on stderr.
rdump() {
  debugfs -R "rdump / $2" "$1" 2>&1 >/dev/null | { grep -v '^debugfs [0-9]' || true; } >&2
}

# Writes the AZ0x boot partition's files to $1. Gen 2 keeps its kernel, initrd
# and device trees there, not in the rootfs: an ext4 holding kernel.fit, a
# U-Boot FIT whose images are stored after its own tree (mkimage -E). The
# FIT's images go in $1/fit, each named after its node, after checking its
# SHA-256: device trees as <name>.dtb and, decompiled, <name>.dts. kernel.its
# is the FIT's own tree, decompiled.
az0x_boot() {
  az0x_partition boot "$work/boot.ext4"
  rdump "$work/boot.ext4" "$1"
  local fit=$1/kernel.fit out=$1/fit base node off size file want w
  if [[ ! -f $fit ]]; then
    echo "error: the boot partition has no kernel.fit" >&2
    exit 1
  fi
  mkdir "$out"
  dtc -q -I dtb -O dts -o "$out/kernel.its" "$fit"
  # The images start after the tree (its size is at byte 4), 4-byte aligned.
  base=$((($(od -An -tu4 --endian=big -j 4 -N 4 "$fit" | tr -d ' ') + 3) / 4 * 4))
  for node in $(fdtget -l "$fit" /images); do
    if ! off=$(fdtget "$fit" "/images/$node" data-offset 2>/dev/null); then
      echo "error: kernel.fit's $node isn't stored after the tree; this layout isn't supported" >&2
      exit 1
    fi
    size=$(fdtget "$fit" "/images/$node" data-size)
    file=$out/$node
    [[ $(fdtget "$fit" "/images/$node" type) == flat_dt ]] && file=$out/${node#fdt-}.dtb
    dd if="$fit" of="$file" iflag=skip_bytes,count_bytes bs=1M skip=$((base + off)) count="$size" status=none
    if [[ $(fdtget "$fit" "/images/$node/hash-1" algo 2>/dev/null) == sha256 ]]; then
      # fdtget prints the hash as 32-bit hex words, without leading zeros.
      want=
      for w in $(fdtget -t x "$fit" "/images/$node/hash-1" value); do
        want+=$(printf '%08x' "0x$w")
      done
      if [[ $(sha256sum <"$file" | cut -c1-64) != "$want" ]]; then
        echo "error: kernel.fit's $node doesn't match its checksum; the image is damaged" >&2
        exit 1
      fi
    fi
    [[ $file == *.dtb ]] && dtc -q -I dtb -O dts -o "${file%.dtb}.dts" "$file"
  done
}

# mpcimg2 writes a temporary file next to the image, so it gets a link to the
# image in a writable folder. It prints its errors on stdout, and a banner
# (name, URL) that isn't about the image.
mpcimg2_run() {
  ln -sf "$image" "$work/image.img"
  if ! mpcimg2 "$1" "$work/image.img" "${@:2}" >"$work/mpcimg2.out"; then
    sed '1,/^(c)/d' "$work/mpcimg2.out" >&2
    exit 1
  fi
}

if [[ $action == info ]]; then
  if [[ $magic == AZ0x ]]; then
    az0x_info
  else
    mpcimg2_run -i
    echo "Format                : AZ01"
    sed '1,/^(c)/d; /^$/d' "$work/mpcimg2.out"
  fi
  exit
fi

# The root filesystem, as an ext4 file, then its files in a folder: debugfs
# reads ext4 without a mount, which a container can't do unprivileged.
if [[ $magic == AZ0x ]]; then
  az0x_partition rootfs "$work/rootfs.ext4"
else
  mpcimg2_run -r "$work/rootfs.ext4"
fi
root=$work/root
mkdir "$root"
rdump "$work/rootfs.ext4" "$root"

case "$action" in
  extract)
    # Straight from the ext4: copying from $root fails on Docker Desktop's
    # shared folders, which refuse some modes (e.g. 555 on /proc).
    rdump "$work/rootfs.ext4" /out
    chown -R "$HOST_UID:$HOST_GID" /out
    if [[ $magic == AZ0x ]]; then
      az0x_boot /out-boot
      chown -R "$HOST_UID:$HOST_GID" /out-boot
    fi
    # Some names differ only by case (e.g. libxt_dscp.so and libxt_DSCP.so),
    # and a case-insensitive disk, as macOS's is by default, keeps one of each.
    if (($(find /out | wc -l) < $(find "$root" | wc -l))); then
      echo "warning: the folder's disk ignores case, so it kept only one of each of these (firmware:list shows them all):" >&2
      (cd "$root" && find . | tr '[:upper:]' '[:lower:]' | sort | uniq -d) | sed 's/^\./  /' >&2
    fi
    ;;
  list)
    # One line per file, sorted by path: path, type (f, d, l; rdump skips
    # special files), mode, uid:gid, size (- for folders) and SHA-256 (for
    # files) or the link's target.
    cd "$root"
    find . -type f -print0 | xargs -0 -r sha256sum | sed 's/^\([0-9a-f]*\)  \.\(.*\)$/\2\t\1/' >"$work/sums"
    find . -printf '%p\t%y\t%m\t%U:%G\t%s\t%l\n' | sed 's/^\.//; s/^\t/\/\t/' |
      awk -F '\t' -v OFS='\t' '
        NR == FNR { sum[$1] = $2; next }
        { size = $2 == "d" ? "-" : $5; extra = $2 == "f" ? sum[$1] : $6
          print $1, $2, $3, $4, size, extra }
      ' "$work/sums" - | LC_ALL=C sort
    ;;
esac
