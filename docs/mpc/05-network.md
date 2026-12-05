# 5. Network

## 5.1 Discovery

The device advertises itself over mDNS/DNS-SD as **`_inmusic-device._tcp`**, from `DeviceControlServer` (Network MIDI), on port 51000. Both generations ship the same advertiser (`_inmusic-device` is in `DeviceControlServer.bin` in both images). It does **not** advertise `_ssh._tcp`.

```sh
dns-sd -B _inmusic-device._tcp local.                       # browse (macOS)
dns-sd -L "<instance name>" _inmusic-device._tcp local.     # resolve
```

**Record** *(observed)*. The examples are an MPC X SE's; Gen 2 is expected to follow the same format, since it ships the same advertiser **(unverified)**.

| Field | Format | Example | Scope |
|---|---|---|---|
| Instance name | `<MAC with dashes>-<index>-<model>--<SERIAL>` | `<MAC>-0001-MPC-X-SE--<SERIAL>` | device |
| Host, port | `<host name>.local.:51000` | `mpc-x-se.local.:51000` | model ([§5.2](#52-host-names)) |
| `device-name` | `<pretty name>  <SERIAL>` (two spaces) | `MPC X SE  <SERIAL>` | device |
| `device-product-id` | | `Network MIDI` | all |
| `device-product-guid` | contains `E809`, Akai's USB vendor ID `0x09E8` little-endian | `01020304E8090000534D0000DECAFBAD` | product line **(unverified)** |
| `device-instance-guid` | embeds the MAC | `<INSTANCE-GUID>` | device |
| `device-instance-location` | the MAC, colon-separated | `<MAC>` | device |
| `device-instance-index` | | `0001` | |

Identify a device by `device-instance-guid` or by the serial number in the instance name ([§1.3](01-models.md#13-identifiers)).

## 5.2 Host names

At boot, `/usr/sbin/az0x-setup-hostname` (both generations) reads the device tree's `inmusic,product-code`, looks it up in `/usr/lib/az0x-hostname.d/<code>.conf`, and writes `/run/hostname` and `/run/machine-info` (`/etc/hostname` and `/etc/machine-info` link to them). The values per model are in the [model matrix](01-models.md#12-model-matrix).

**Host names are per model, not per device.** Two devices of one model, or a Gen 1 and Gen 2 model of the same name (One, Key 37), advertise the same `<host name>.local`; mDNS then renames one of them (e.g. `mpc-one-2.local`) **(unverified)**. A client must not treat the host name as an identity.

The name the user gives the device on the MPC is stored apart, in `DCS_UserDefinedDeviceName.var` ([§3.7](03-storage.md#37-system-data)). Whether `device-name` follows it is **unverified**.

## 5.3 Ports

*(observed)* Mapped from `/proc/net/*` and socket inodes on a Gen 1 MPC. Gen 2 ships the same services ([§2.4](02-system.md#24-services)), so it presumably listens on the same ports **(unverified)**.

| Port | Protocol | Process | Purpose |
|---|---|---|---|
| 22 | TCP | `sshd` | SSH and SFTP; only while the Developer Panel is on ([§4](04-access.md)) |
| 53 | TCP, UDP | `connmand`, `systemd-resolved` | DNS |
| 80 | TCP | `az0x-webserver` | HTTP; purpose unknown (below) |
| 5353 | UDP | `DeviceControlServer`, `systemd-resolved` | mDNS |
| 8080 | UDP | `az01-script-runner` | unknown |
| 41401 | TCP | `MPC` | presumably the remote screen ([§6.4](06-application.md#64-remote-screen)) |
| 50006 | UDP | `DeviceControlServer` | unknown |
| 51000 | TCP, UDP | `DeviceControlServer` | Network MIDI; the advertised port |
| high ports | UDP | `connmand` | |

**`az0x-webserver`** *(observed)* answers as `Server: AZ0X Web Server/0.6.2+git4470af9`. `/` returns a JSON 404 (`No document root set`) and sets a `sessionID` cookie, with strict security headers (CSP, `X-Frame-Options: DENY`). It may be the Developer Panel's backend **(unverified)**.
