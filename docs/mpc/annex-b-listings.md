# Annex B. Reference listings

From the 3.10.1 update images.

## B.1 Partitions

From the mount units and generators. PARTUUIDs are fixed in the images, so they are the same on every device of a generation.

| Mount | Gen 1 | Gen 2 |
|---|---|---|
| `/` | `root=PARTUUID=<…>` (set by the boot loader) | `/dev/mmcblk0p10`, under dm-verity |
| `/data` | PARTUUID `931ad49d-ad59-0849-833a-9bf00af5b60e` | PARTUUID `d6a62570-4c37-4a42-ae77-8f45bcbfda65` |
| `/synths` (eMMC) | PARTUUID `25c774f7-1b5e-ba46-9a61-ab2c2b6a7fb5` (X SE, Key 61) | the same PARTUUID (One, Key 37, Force) |
| `/synths` (NVMe) | | `/dev/disk/by-path/platform-a40000000.pcie-pci-0000:01:00.0-nvme-1-part1` (XL, Live III) |
| `/sdcard` | `/dev/disk/by-path/platform-ff0c0000.dwmmc-part1` (X, X SE, Live, Live II, Key 61) | `/dev/disk/by-path/platform-fe2c0000.mmc-part1`, but no Gen 2 model sets `internal-sd-fitted` |
| `/storage` | PARTUUID `3857e64c-f4b9-5946-961b-3e20e0089aa1` (One, Key 37; on One+ as `/storage-lower`) | PARTUUID `49e572b2-4cad-4d91-8f3d-13e8829f7d00`, inside `/data/user-storage-image` (One, Key 37, Force) |
| `/nvme` | | `/dev/disk/by-path/platform-a40000000.pcie-pci-0000:01:00.0-nvme-1-part2` (XL, Live III) |
| `/factory` | | PARTUUID `f2a055c0-1536-5020-a0c9-3944f89ba52b` |
| `/content` | | PARTUUID `4054a70b-cc6a-4ac8-9a97-2a716b05bbb4` (unused) |

## B.2 Device trees

### B.2.1 Gen 1

Files in the root filesystem's `/boot`:

```
rk3288-az01-acv5s.dtb      rk3288-az01-acvm-c.dtb       rk3288-az01-mpc-acv8-c.dtb
rk3288-az01-acva-c.dtb     rk3288-az01-acvm.dtb         rk3288-az01-mpc-acv8.dtb
rk3288-az01-acva.dtb       rk3288-az01-mpc-acv5-c.dtb   rk3288-az05-acva2.dtb
rk3288-az01-acvb-c.dtb     rk3288-az01-mpc-acv5.dtb     rk3288-az05-acvm.dtb
rk3288-az01-acvb.dtb                                    rk3288-az05-acvr.dtb
```

Also in `/boot`: `zImage` (with `zImage-6.18.44-az01-2026-08-10-rt6`) and `boot.scr.uimg`.

### B.2.2 Gen 2

The `boot` partition holds a single file, `kernel.fit`: a U-Boot FIT image (description "Kernel image for rk3588s-az04b-acva3, rk3588s-az04b-acvr2, rk3588s-az04b-ada2s, rk3588-az04-acvc, rk3588-az04-acvg").

| FIT node | Contents |
|---|---|
| `images/kernel` | the Linux kernel (`arm64`) |
| `images/ramdisk` | an initrd |
| `images/fdt-<device tree>` | one device tree per model (below) |
| `images/fdt-cmdline` | a device tree holding only the kernel command line (below) |
| `configurations/conf-<device tree>` | per model: the kernel, the ramdisk, its device tree and `fdt-cmdline`; signed (`sha256,rsa2048`, key `akai-1`). Default: `conf-rk3588s-az04b-acva3` |

Each image is hashed with SHA-256.

| Device tree | `compatible` | `model` | `inmusic,product-code` |
|---|---|---|---|
| `rk3588s-az04b-acva3` | `inmusic,acva3`, `inmusic,az04b`, `inmusic,az04`, `rockchip,rk3588s` | Akai Professional MPC One (Gen 2) | `ACVA3` |
| `rk3588s-az04b-acvr2` | `inmusic,acvr2`, `inmusic,az04b`, `inmusic,az04`, `rockchip,rk3588s` | Akai Professional MPC Key 37 (Gen 2) | `ACVR2` |
| `rk3588s-az04b-ada2s` | `inmusic,ada2s`, `inmusic,az04b`, `inmusic,az04`, `rockchip,rk3588s` | Akai Professional Force (Gen 2) | `ADA2S` |
| `rk3588-az04-acvc` | `inmusic,acvc`, `inmusic,az04`, `rockchip,rk3588` | Akai Professional MPC XL | `ACVC` |
| `rk3588-az04-acvg` | `inmusic,acvg`, `inmusic,az04`, `rockchip,rk3588` | Akai Professional MPC Live III | `ACVG` |

Kernel command line (`fdt-cmdline`'s `bootargs`; the root hash and salt shortened):

```
ro rfkill.default_state=0 systemd.getty_auto=n fsck.repair=yes  -- --table="1 /dev/mmcblk0p10 /dev/mmcblk0p10 1024 1024 661454 661454 sha256 67f13d8d…5d0b1442 306a938d…52a9cbb3"
```

The `--table` argument is a dm-verity table: version 1, data and hash device `/dev/mmcblk0p10`, 1024-byte blocks, 661,454 data blocks (677 MB), with the hash tree after them on the same partition, SHA-256, root hash, salt. It comes after `--`, so it goes to the initrd's init rather than the kernel.
