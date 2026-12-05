# 1. Models

## 1.1 Generations

The MPC line runs on two hardware platforms. Akai publishes one update image per generation, and every model of a generation runs the same root filesystem; what differs by model is decided at boot from the device tree ([§7.2](07-firmware.md#72-what-differs-between-models)).

| | Gen 1 | Gen 2 |
|---|---|---|
| SoC | Rockchip RK3288 | Rockchip RK3588 (XL, Live III) or RK3588S (One, Key 37, Force) |
| CPU | 4 cores, Cortex-A17 | 8 cores: 4× Cortex-A76, 4× Cortex-A55 |
| GPU | Mali-T760 | Mali Valhall (CSF) |
| Architecture | 32-bit ARM (`armv7l`, `armhf`) | 64-bit ARM (`aarch64`) |
| Boards | `az01`, `az05` (newer models) | `az04` (RK3588; the sources also say AZ04a), `az04b` (RK3588S) |
| Distribution ID | `az01` | `az04` |
| Boot | U-Boot script loads the kernel and device tree from the rootfs's `/boot`; boot loader not in the update image | signed FIT (kernel, initrd, device trees) in a `boot` partition; boot loader in the update image, one per model ([§7.5](07-firmware.md#75-boot)) |
| Root filesystem checked at boot | no | dm-verity |
| `/etc` and `/var` | writable overlays on `/data` | read-only; only `/var/lib` is writable, bound from `/data` ([§3.2](03-storage.md#32-system-mounts)) |
| Internal SD card | some models | none |
| Update image | AZ01, unsigned | AZ0x, signed (`akai-1`) |

Both run the same Yocto distribution, build, MPC application and access configuration ([§2.2](02-system.md#22-operating-system)); most binaries differ only by CPU.

## 1.2 Model matrix

| Model | Gen | Product code | Board / device trees | Host name | Pretty name | User content | Factory content |
|---|---|---|---|---|---|---|---|
| MPC X | 1 | `ACV5` | `az01`: `mpc-acv5`, `mpc-acv5-c` | `mpc-x` | MPC X | `/sdcard` (internal SD card) | not mounted¹ |
| MPC X SE | 1 | `ACV5S` | `az01`: `acv5s` | `mpc-x-se` | MPC X SE | `/sdcard` (internal SD card) | `/synths` (eMMC) |
| MPC Live | 1 | `ACV8` | `az01`: `mpc-acv8`, `mpc-acv8-c` | `mpc-live` | MPC Live | `/sdcard` (internal SD card) | not mounted¹ |
| MPC Live II | 1 | `ACVB` | `az01`: `acvb`, `acvb-c` | `mpc-live-ii` | MPC Live II | `/sdcard` (internal SD card) | not mounted¹ |
| MPC Key 61 | 1 | `ACVM` | `az01`: `acvm`, `acvm-c`; `az05`: `acvm` | `mpc-key-61` | MPC Key 61 | `/sdcard` (internal SD card) | `/synths` (eMMC) |
| MPC One | 1 | `ACVA` | `az01`: `acva`, `acva-c` | `mpc-one` | MPC One | `/storage` (eMMC) | not mounted |
| MPC One+ | 1 | `ACVA2` | `az05`: `acva2` | `mpc-one-mk2` | MPC One+ | `/storage` (eMMC, overlaid with an image file)² | not mounted |
| MPC Key 37 | 1 | `ACVR` | `az05`: `acvr` | `mpc-key-37` | MPC Key 37 | `/storage` (eMMC) | not mounted |
| MPC One (Gen 2) | 2 | `ACVA3` | `az04b`: `acva3` | `mpc-one` | MPC One | `/storage` (image file on `/data`)³ | `/synths` (eMMC) |
| MPC Key 37 (Gen 2) | 2 | `ACVR2` | `az04b`: `acvr2` | `mpc-key-37` | MPC Key 37 | `/storage` (image file on `/data`)³ | `/synths` (eMMC) |
| MPC XL | 2 | `ACVC` | `az04`: `acvc` | `mpc-xl` | MPC XL | `/nvme` (NVMe) | `/synths` (NVMe) |
| MPC Live III | 2 | `ACVG` | `az04`: `acvg` | `mpc-live-iii` | MPC Live III | `/nvme` (NVMe) | `/synths` (NVMe) |
| Force (Gen 2) | 2 | `ADA2S` | `az04b`: `ada2s` | `force` | Force | `/storage` (image file on `/data`)³ | `/synths` (eMMC) |

Storage per model comes from the images' mount units ([§3.3](03-storage.md#33-mounts-by-model)).

1. Where these models keep factory content is unknown.
2. The One+'s content partition is small, so `/storage` is an overlay of it and an ext4 image file on `/data` ([§3.3.1](03-storage.md#331-gen-1)).
3. A partition inside `/data/user-storage-image` ([§3.3.2](03-storage.md#332-gen-2)).

**Notes**

- **Device tree names** are shown without the `<SoC>-<board>-` prefix (e.g. `rk3288-az01-`, `rk3588s-az04b-`) and the `.dtb` suffix; all are listed in [Annex B.2](annex-b-listings.md#b2-device-trees). The Gen 1 `-c` variants are presumably hardware revisions.
- **Host names are not unique.** Two devices of the same model share one, as do the One and One (Gen 2), and the Key 37 and Key 37 (Gen 2) ([§5.2](05-network.md#52-host-names)).
- **Force (Gen 2)** is in the Gen 2 MPC image, but Akai's download page lists only the MPC models for it.
- **`/sdcard`** exists on every model as a folder of the root filesystem. Only models with an internal SD card mount anything there; on the others it is an empty, read-only folder.

## 1.3 Identifiers

| Identifier | Scope | Where to read it |
|---|---|---|
| Product code | per model | device tree: `/sys/firmware/devicetree/base/inmusic,product-code` |
| Device tree model | per model | device tree `model`, e.g. `Akai Professional MPC X SE` |
| Host name, pretty name | per model | `/etc/hostname`, `/etc/machine-info`; mDNS ([§5.2](05-network.md#52-host-names)) |
| USB ID | per model | update image header ([§7.3](07-firmware.md#73-az01-format-gen-1), [§7.4](07-firmware.md#74-az0x-format-gen-2)) |
| `device-product-guid` | per product line **(unverified)** | mDNS TXT record ([§5.1](05-network.md#51-discovery)) *(observed)* |
| Serial number | per device | mDNS instance name and `device-name` *(observed)* |
| `device-instance-guid` | per device (embeds the MAC) | mDNS TXT record *(observed)* |
| User-defined device name | per device | `DCS_UserDefinedDeviceName.var` in the persistent `/var/lib` ([§3.7](03-storage.md#37-system-data)) |

**Identify a device by its `device-instance-guid` or serial number**, never by host name, IP address or SSH host key (the host key is shared by every MPC; [§4.7](04-access.md#47-host-key)).

**USB IDs** (vendor `0x09E8`, Akai):

| Gen 2 model | USB ID |
|---|---|
| MPC One (Gen 2), `ACVA3` | `0x09E84000` |
| MPC Key 37 (Gen 2), `ACVR2` | `0x09E84001` |
| Force (Gen 2), `ADA2S` | `0x09E84004` |
| MPC Live III, `ACVG` | `0x09E84058` |
| MPC XL, `ACVC` | `0x09E8405A` |

The Gen 1 image lists its eight USB IDs (`0x09E8403A`, `403B`, `4046`, `4047`, `404B`, `4052`, `4056`, `4057`) apart from its eight device-tree IDs, so which ID belongs to which model is **unverified**.

Other inMusic product codes (`ACV0`, `ACV1`, `ACV7`, `ACVF`, …) belong to controllers and desktop products *(community)*.
