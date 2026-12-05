# MPC system reference

Technical reference for the software and system of modern Akai MPC standalone devices: every model that runs **MPC 3.10.1 or later**, in both hardware generations. It describes what a client on the local network can rely on (discovery, SSH, SFTP, the filesystem) and how the system is built and updated.

## Scope and sources

This reference describes **MPC 3.10.1**. Later versions may differ.

| Source | Marking | Covers |
|---|---|---|
| Update images | none | The official 3.10.1 update images of both generations, read offline ([§7](07-firmware.md)). They show what every model ships: files, configuration, mount units, device trees |
| Running device | *(observed)* | A Gen 1 MPC on 3.10.1, examined over SSH with read-only commands. It shows what images can't: processes, ports, the mDNS record, shipped content, behaviour. No Gen 2 device has been examined |
| Community research | *(community)* | Mainly [TheKikGen/MPC-LiveXplore](https://github.com/TheKikGen/MPC-LiveXplore) and its wiki |
| Inference | **unverified** | Anything not established by one of the above |

**Generations.** A statement that names no generation holds for both. Where they differ, a table has a Gen 1 and a Gen 2 column, or the text names the generation. An *(observed)* fact is expected to hold on Gen 2 when its image ships the same code or configuration, which the text says where it matters.

Device-specific identifiers are shown as placeholders: `<SERIAL>`, `<MAC>`, `<INSTANCE-GUID>`.

## Contents

1. [Models](01-models.md): the two generations compared, the model matrix, identifiers.
2. [System](02-system.md): hardware, operating system, accounts, services.
3. [Storage](03-storage.md): system mounts, user and factory content by model, system data, removable drives.
4. [Access](04-access.md): the Developer Panel, SSH, SFTP, locking access down, the host key.
5. [Network](05-network.md): discovery, host names, ports.
6. [Application](06-application.md): the MPC application, settings files, plugins, remote screen.
7. [Firmware](07-firmware.md): update images, their formats, boot, integrity.

**Annexes**

- A. [Working on the device](annex-a-userland.md): the BusyBox userland and useful commands.
- B. [Reference listings](annex-b-listings.md): partition sources and device trees.
- C. [Open questions](annex-c-open-questions.md).

## Terms

| Term | Meaning |
|---|---|
| **Gen 1**, **Gen 2** | The two hardware generations, each with its own update image ([§1.1](01-models.md#11-generations)) |
| **Product code** | inMusic's identifier for a model, e.g. `ACV5S` for the MPC X SE. The device tree carries it as `inmusic,product-code` |
| **Device tree flag** | A property under `/sys/firmware/devicetree/base/chosen/inmusic,<flag>` that turns model-specific mounts on ([§3.3](03-storage.md#33-mounts-by-model)) |
| **Developer Panel** | The setting that turns on SSH with a passwordless root login ([§4](04-access.md)) |
| **User content** | The writable storage for projects, samples and expansions: `/sdcard`, `/storage` or `/nvme`, by model |
| **Factory content** | The read-only partition of instruments and patterns shipped with the device, mounted at `/synths` |

## References

- MPC 3.10.1 release notes: <https://cdn.inmusicbrands.com/Software/MPC/MOPN4PCOPEN/MPC%203.10.1%20-%20Release%20Notes.pdf>
- Akai firmware downloads: <https://www.akaipro.com/downloads-and-support/downloads/firmware/mpc/>
- Official remote screen viewer: <https://github.com/inmusic-software/mpc-remote-screen>
- TheKikGen MPC-LiveXplore (repository and wiki): <https://github.com/TheKikGen/MPC-LiveXplore>
- TheKikGen bootstrap (VNC4MPC and other modules): <https://github.com/TheKikGen/MPC-LiveXplore-bootstrap>
