# 7. Firmware

## 7.1 Update images

Akai publishes **one update image per generation**, not one per model, on its [firmware page](https://www.akaipro.com/downloads-and-support/downloads/firmware/mpc/). The page is rendered by JavaScript; the links are in `https://www.akaipro.com/page-data/downloads-and-support/downloads/firmware/mpc/page-data.json`.

| 3.10.1 image | Models | Format | Size (bytes) | SHA-256 |
|---|---|---|---|---|
| [`MPC-3.10.1-Gen1-update.img`](https://cdn.inmusicbrands.com/Software/MP3108CNOVOP/MPC-3.10.1-Gen1-update.img) | X, X SE, Live, Live II, One, One+, Key 37, Key 61 | AZ01 | 168,021,920 | `1df320c8b4f8a5ce4f212a6b89d6009bed3e794278a0ecb0ed609a5f0bf55364` |
| [`MPC-3.10.1-Gen2-update.img`](https://cdn.inmusicbrands.com/Software/MP3108CNOVOP/MPC-3.10.1-Gen2-update.img) | Live III, XL, One (Gen 2), Key 37 (Gen 2), Force (Gen 2) | AZ0x | 377,572,576 | `b24857470114d354e370ffaecfb44a83ed435bf7dff65d8b982ebc8cac475b0a` |

The page also offers desktop updaters for each generation, which flash the device over USB.

Gen 1 keeps the last downloaded image at `/data/az01-update.img`, byte-identical to the download *(observed)*.

The repository's `firmware:info`, `firmware:list` and `firmware:extract` tasks read both formats (see `CONTRIBUTING.md`).

## 7.2 What differs between models

- **Within a generation, the root filesystem is identical** byte for byte (and, on Gen 2, so are the `boot` and `recovery` partitions; only the boot loader is per model). Model-specific behaviour comes from the device tree chosen at boot: it sets the flags that turn mount units on ([§3.3](03-storage.md#33-mounts-by-model)) and the product code that scripts read (e.g. the host name, [§5.2](05-network.md#52-host-names)).
- **Between generations**, the distribution and build are the same ([§2.2](02-system.md#22-operating-system)), but the CPU architecture differs. Of 11,587 (Gen 1) and 11,801 (Gen 2) paths, 11,275 are in both, and 446 of those differ, mostly binaries.

| Only in Gen 1 (312 paths) | Only in Gen 2 (526 paths) |
|---|---|
| kernel and device trees in `/boot`, `/opt/ramfs-update.squashfs`, `az01-*` tools (e.g. `az01-usbsata-fixer`, `az01-machine-id`), `acvs-content-*`, touch and XMOS firmware updaters, `/storage-lower`, the `/etc` and `/var` overlay units | kernel modules, OP-TEE client libraries (`libteec`), `az0x-usb-gadget`, `az04-*` tools (`az04-synths-generator`, `az04-reset-bootcount`), `acvs-user-partition`, `acvg-nvme-update`, `/nvme`, `/content`, `/factory` |

- **Not in any image:** `/data` (made on first boot), user content and factory content (shipped per model). Their contents cannot be learnt from images.

## 7.3 AZ01 format (Gen 1)

Little-endian, with length-prefixed strings. TheKikGen's `mpcimg2` reads it (images from 3.4 on) and can rebuild one from a modified rootfs of exactly the same size *(community)*. Offsets as in 3.10.1:

| Offset | Value | Meaning (inferred) |
|---|---|---|
| `0x00` | `AZ01` | magic |
| `0x04` | `1` | format version |
| `0x08` | `0x108` (`0x74` in Force images, per `mpcimg2`) | header length, presumably |
| `0x0C` | length, then `SNAPSHOT-<yyyymmddHHMMSS>` | version (3.10.1: `SNAPSHOT-20261107130239`) |
| `0x28` | count (8), then length-prefixed strings, 4-byte aligned | compatible device trees: `inmusic,acv5`, `acv8`, `acva`, `acva2`, `acvb`, `acvm`, `acvr`, `acv5s` |
| `0xCC` | count (8), then u32 each | USB IDs ([§1.3](01-models.md#13-identifiers)) |
| `0xF0` | length, then `MPC upgrade…` | title |
| `0x154` | | `PARTL` entry for `rootfs` with a SHA-1 of its data, the XZ stream (an ext4 image, 453 MB unpacked), then an `EOF` tag |

The image holds the rootfs only (the kernel and device trees are inside it) and ends after the `EOF` tag: **it carries no signature**.

## 7.4 AZ0x format (Gen 2)

Not read by `mpcimg2`; decoded for this reference, as far as it is understood. Little-endian; every string field is an offset into the string table.

| Offset | Field | Points to |
|---|---|---|
| `0x00` | `AZ0x` | magic |
| `0x0C` | u32 | **string table**: NUL-terminated strings |
| `0x14` | u32 | **model table**: per model, u32 USB ID and u32 product code ([§1.3](01-models.md#13-identifiers)) |
| `0x18` | u32 | **partition table**: per partition, 64 bytes: tag (`BOOT`, `PART`, `PARR`), u32 flags, u64 offset, u64 size, u32 name, u32 models (a bit per model-table entry; 0 for all), SHA-256 of the data |
| `0x24`, `0x26` | u16, u16 | number of models, number of partitions |
| `0x28`, `0x2C` | u32, u32 | number of signatures, their offset: per signature, u32 key name, u32 0, 256 bytes (RSA-2048 by its size) |
| `0x30`, `0x34` | u32, u32 | version, title |

Each partition's data is an XZ stream. What the signature covers is unknown.

**Partitions** of 3.10.1 (`SNAPSHOT-20261107130240`):

| Tag, name | Models | Size (XZ) | Contents |
|---|---|---|---|
| `BOOT` (×5) | one each | ~1.7 MB | boot loader: U-Boot FIT with OP-TEE (`plat-rockchip/rk3588`) |
| `PARR` `recovery` | all | 15 MB | recovery system |
| `PART` `boot` | all | 15 MB | ext4 (31 MB) holding `kernel.fit`: a U-Boot FIT with the kernel, an initrd, one device tree per model and the kernel command line, each model's configuration signed ([Annex B.2.2](annex-b-listings.md#b22-gen-2)) |
| `PART` `rootfs` | all | 338 MB | ext4 (699 MB) |

## 7.5 Boot

| Step | Gen 1 | Gen 2 |
|---|---|---|
| Boot loader | U-Boot, not in the update image | U-Boot with OP-TEE, one per model, in the update image (`BOOT` partitions) |
| Kernel source | the rootfs's `/boot`, by `boot.scr.uimg`: loads `zImage` and the model's device tree, applies `rk3288-az01b.dtbo` if present, adds `fsck.repair=yes`, then `bootz` | `kernel.fit` in the `boot` partition: the model's signed configuration selects kernel, initrd, device tree and command line ([Annex B.2.2](annex-b-listings.md#b22-gen-2)) |
| Early boot | none: the kernel mounts the root partition read-only | initrd `az0x-init` v1.4.2: shows a splash (`az0x-splash`), reads `inmusic,startup-mode` (`normal` or `update-mode`), sets up the root filesystem under dm-verity from the command line's table, then `switch_root` |
| Root filesystem | `root=PARTUUID=<…>` | `/dev/mmcblk0p10` (from the dm-verity table) |
| Health | | `az04-reset-bootcount` zeroes the RK806's boot counter 10 minutes after boot; presumably the boot loader falls back (e.g. to `recovery`) after repeated failed boots **(unverified)** |
| Recovery | `/opt/ramfs-update.squashfs`, presumably | the `recovery` partition |

## 7.6 Integrity and signing

| | Gen 1 | Gen 2 |
|---|---|---|
| Image integrity | SHA-1 of the rootfs | SHA-256 per partition |
| Image signature | none | `akai-1` (RSA-2048) |
| Signature enforced on update | nothing to enforce | **unverified** |
| Boot configuration signed | no | yes: each model's FIT configuration (kernel, initrd, device tree, command line), `sha256,rsa2048`, key `akai-1` |
| Root filesystem checked at boot | no: no dm-verity | dm-verity, its root hash in the signed command line |

**On the device, in both generations:** `/usr/lib/az0x/pubkeys/akai-1.pub` (451 bytes, consistent with a PEM RSA-2048 public key) and `/usr/lib/az0x/trusted-verity-digests` (38 bytes), identical in the two images.

**Consequence for modified firmware:** on Gen 1 nothing checks the root filesystem, so a modified image installs and boots *(community)*. On Gen 2, a modified root filesystem no longer matches the root hash in the signed command line, so it boots only if the FIT is re-signed with Akai's key, assuming the boot loader enforces the signature **(unverified)**.

**Autorun** runs scripts from external drives, gated by an `autorun.check` hash; a community bypass works up to firmware 3.9 *(community)*.

## 7.7 Updates and persistence

An update replaces the root filesystem whole (and, on Gen 2, the boot loader, `boot` and `recovery` partitions). `/data` and user content persist *(community)*. Consequences:

- changes to the root filesystem do not survive an update (and on Gen 2 cannot be made at all, §7.6);
- what persists of the system's own state is on `/data`: the `/etc` and `/var` overlays on Gen 1, `/var/lib` on Gen 2 ([§3.2](03-storage.md#32-system-mounts));
- SSH access configuration on `/data` persists on both ([§4.6](04-access.md#46-requiring-keys));
- the host key, on the root filesystem, follows the firmware ([§4.7](04-access.md#47-host-key)).
