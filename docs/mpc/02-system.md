# 2. System

## 2.1 Hardware

From the device trees, which every model of a generation shares in these respects.

| Component | Gen 1 | Gen 2 |
|---|---|---|
| SoC | Rockchip RK3288 | Rockchip RK3588 (XL, Live III) or RK3588S (One, Key 37, Force) |
| CPU | 4× Cortex-A17 | 4× Cortex-A76, 4× Cortex-A55 |
| GPU | Mali-T760 (`panfrost` driver *(observed)*) | Mali Valhall (CSF) |
| Touch controller | Ilitek (ILI2118 *(observed)*); its firmware is updated at boot (`touch-fw-update`) | Ilitek |
| Real-time clock | HYM8563 | HYM8563 |
| Wi-Fi | Broadcom FullMAC (`brcmf`) on `az01` boards; not in the `az05` device trees | not in the device trees |
| Audio | XMOS USB audio; its firmware is updated at boot (`xmos-update`) | unknown |
| Power management | | RK806, which holds the boot counter ([§7.5](07-firmware.md#75-boot)) |
| Storage | eMMC; internal SD card on some models ([§3.3](03-storage.md#33-mounts-by-model)) | eMMC; NVMe on XL and Live III |

**Real-time cores.** Gen 1's kernel command line reserves cores 2–3 for real-time work (`isolcpus=2-3`), so `nproc` reports 2 *(observed)*. Gen 2's reserves none.

Memory size varies by model and isn't in the images.

## 2.2 Operating system

| Property | Gen 1 | Gen 2 |
|---|---|---|
| Distribution | Yocto/OpenEmbedded `az0x (inMusic Brands AZ0x base distribution) 5.0.18 (scarthgap)`, `ID=az01` | the same, `ID=az04` |
| Build | `/etc/version` `20261106132031`; `AZ0X_VERSION=9a27d579`; `BUILD_TAG=jenkins-ACVS-MPC3-SME0-MPC3-Yocto-629` | the same version and build; `BUILD_TAG=jenkins-ACVS-MPC3-SME5-MPC3-Yocto-571` |
| Release files | `/etc/az0x-release`, `/etc/az01-release` | `/etc/az0x-release` |
| Kernel | `6.18.44-az01-2026-08-10-rt6`, SMP **PREEMPT_RT**, `armv7l` | `6.18.44-imb-2026-08-10-rt6`, PREEMPT_RT, `aarch64` |
| Kernel command line | `root=PARTUUID=<…> rootwait ro rfkill.default_state=0 fsck.repair=yes isolcpus=2-3` *(observed)* | `ro rfkill.default_state=0 systemd.getty_auto=n fsck.repair=yes -- --table="<dm-verity table>"` ([Annex B.2.2](annex-b-listings.md#b22-gen-2)) |
| Early boot | none: the kernel mounts the root filesystem | initrd `az0x-init` v1.4.2: activates the dm-verity root, then `switch_root` |
| Init | systemd | systemd |
| C library | glibc (`/lib/ld-linux-armhf.so.3`) | glibc (`/lib/ld-linux-aarch64.so.1`) |
| Root filesystem | ext4, read-only | ext4, read-only, verified by dm-verity |
| Userland | BusyBox 1.36.1 ([Annex A](annex-a-userland.md)) | the same |
| OpenSSH | 9.6p1, with OpenSSL 3.5.6 | the same |

**Common to both:** merged `/usr` (`/bin`, `/lib`, `/sbin` link to `usr/bin`, `usr/lib`, `usr/sbin`; `/var/run` → `../run`, `/var/lock` → `../run/lock`); `/etc/issue` reads `az0x (inMusic Brands AZ0x base distribution) 5.0.18 \n \l`; `/etc/motd` is empty.

## 2.3 Accounts

`/etc/passwd` and `/etc/group` are identical in both generations: Yocto's defaults (`root`, `daemon`, `bin`, …, `nobody`) plus:

| User | UID | Notes |
|---|---|---|
| `systemd-timesync` | 995 | |
| `systemd-resolve` | 996 | |
| `systemd-network` | 997 | |
| `sshd` | 998 | privilege separation; home `/var/run/sshd`, shell `/bin/false` |
| `messagebus` | 999 | |

`root` has the shell `/bin/sh` and the home `/root`. While the Developer Panel is on, its password is empty ([§4.4](04-access.md#44-what-the-developer-panel-changes)).

Factory content keeps the owner **1000:1000**, which no account has ([§3.10](03-storage.md#310-ownership-and-permissions)).

## 2.4 Services

The services each image enables, and the processes they run. The `az01-` prefix is historical: those services run on Gen 2 too.

| Service or process | Role | Gen 1 | Gen 2 |
|---|---|---|---|
| `MPC` (`/usr/bin/MPC`, unit `acvs.service`) | the MPC application ([§6](06-application.md)) | ✓ | ✓ |
| `DeviceControlServer.bin` | Network MIDI and the mDNS advertisement ([§5.1](05-network.md#51-discovery)) | ✓ | ✓ |
| `sshd` | SSH, only while the Developer Panel is on ([§4](04-access.md)) | ✓ | ✓ |
| `az0x-webserver` | HTTP on port 80, purpose unknown | ✓ | ✓ |
| `az01-script-runner` | UDP 8080, purpose unknown | ✓ | ✓ |
| `az01-unsupp-dev` (unit `az01-unsupported-device-daemon`) | unsupported-device daemon (D-Bus `com.inmusicbrands.unsupported_devices`) | ✓ | ✓ |
| `az01-pwrbtn`, `az01-network-midi` | by their names, the power button and Network MIDI **(unverified)** | ✓ | ✓ |
| `az0x-setup-hostname` | sets the host name from the product code ([§5.2](05-network.md#52-host-names)) | ✓ | ✓ |
| `edisksd` | mounts removable drives ([§3.9](03-storage.md#39-removable-drives)) | ✓ | ✓ |
| `crashpad_handler` | crash reporting (Sentry) | ✓ | ✓ |
| `connmand`, `wpa_supplicant`, `bluetoothd` | networking, Wi-Fi, Bluetooth | ✓ | ✓ |
| `systemd-networkd`, `-resolved`, `-timesyncd` | network configuration, DNS, time | ✓ | ✓ |
| `az01-usbsata-fixer` | by its name, USB-SATA adapters **(unverified)** | ✓ | |
| `touch-fw-update`, `xmos-update` | touch controller and XMOS firmware updates | ✓ | |
| `az01-machine-id` | binds `/run/machine-id` over `/etc/machine-id` | ✓ | |
| `acvs-content-resize` | grows `/storage` to its partition (One, One+, Key 37) | ✓ | |
| `acvs-user-partition` | sets up `/storage` from `/data/user-storage-image` ([§3.3.2](03-storage.md#332-gen-2)) | | ✓ |
| `acvg-nvme-update` | installs factory content updates to `/synths` (XL, Live III) | | ✓ |
| `az04-reset-bootcount` (timer, 10 min after boot) | resets the boot counter ([§7.5](07-firmware.md#75-boot)) | | ✓ |

The MPC application's process is titled `MPC 3 Main` *(observed)*. Ports are listed in [§5.3](05-network.md#53-ports).
