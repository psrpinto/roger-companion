# 6. Application

## 6.1 The MPC application

| Property | Gen 1 | Gen 2 |
|---|---|---|
| Binary | `/usr/bin/MPC`, 118 MB (armhf) | `/usr/bin/MPC`, 134 MB (aarch64) |
| Version | `3.10.1.12 (f088e9c8427)` | the same |
| Build | `acvs-sme0` | `acvs-sme5` |
| Framework | JUCE | JUCE |
| Service | `acvs.service` | `acvs.service` |

The two builds are the same application: the same version and source revision, with the same paths, settings and remote screen server compiled in. Its process is titled `MPC 3 Main`, and `/data/Settings/MPC/MPC.running` exists while it runs *(observed)*.

To read the version: `strings /usr/bin/MPC | grep -m3 -E '^3\.[0-9]+\.[0-9]+'`.

The binary embeds libpd (Pure Data) and refers to `/usr/local/lib/pd-externals`.

## 6.2 Settings files

In `/data/Settings/MPC/` on both generations (Gen 1 alias: `/media/az01-internal/Settings/MPC/`). The files below were seen on a Gen 1 MPC *(observed)*.

| File | Format | Contents |
|---|---|---|
| `MPC.settings` | JUCE `PropertiesFile` XML, CRLF, ~85 KB | a flat `<PROPERTIES>` list of `<VALUE name="…" val="…"/>`, e.g. `PadSceneQLink1`. **Sensitive:** holds analytics identifiers (`AnalyticsSettings.PostHog.opaqueId`) |
| `Favorites.json` | JSON | browser favourites |
| `CurrentProject` | text | the current project |
| `MPC.crashinfo` | XML properties | e.g. `CrashDetection.lastStarted` (epoch ms) |
| `MPC.running` | empty | present while the application runs |
| `com.akaipro.hasTriedProgrammingSerialNumber` | empty | marker |

Many `MPC.settings` keys are documented on the MPC-LiveXplore wiki page "MPC-settings-file-properties" *(community)*.

## 6.3 Plugins and content

| Content | Location |
|---|---|
| Installed instruments and effects | `<user content>/Synths/<Vendor> - <Platform> - <Product>/` (user content by model: [§1.2](01-models.md#12-model-matrix)) |
| Factory instruments | `/synths/Synths/`, same layout |
| Shared GUI assets | `Synths/AIR Components/`, `Synths/Generic/` |
| Plugin SDK plugins (3.10.1) | not investigated |

*(observed)* Each plugin folder holds `Plugin Skins/` and `Presets/`, and may hold `Content/` and `version.xml`. Examples of folder names: `AIR Music Technology - MPC - AIR Chorus`, `AIR Music Technology - Qubiq - AIR Utility`, `MSXII Sound Design - Qubiq - Fly Tape II`.

## 6.4 Remote screen

**On the device**, the application (both generations) contains `remote_screen::RemoteScreenServer` and `RemoteScreenSharing`, wired to the enhancement settings and to a `MasterOutputTap` for audio. The application listens on TCP **41401** *(observed)*, presumably for it.

**History** *(community)*: the feature existed hidden before 3.10. MPC 2.7.2 accepted a `--remotescreen` (`-r`) flag, and MPC 2.10 checked for a flag file at `/media/az01-internal/Settings/MPC/remoteScreen`. MPC 3.10.1 made it the supported Remote Screen enhancement: screen viewing, audio streaming, optional remote control, screenshots and recording.

**Official viewer:** [inmusic-software/mpc-remote-screen](https://github.com/inmusic-software/mpc-remote-screen), **closed source** (the repository holds only documentation and release binaries; v1.5 for macOS and Windows, Linux builds described).

| Aspect | Detail |
|---|---|
| Connection | the MPC's address and a **password**; the port can optionally be shown. Where the password is set on the device is unknown |
| Features | remote control (mouse, touch, keyboard), audio, scaling, full screen, PNG screenshots, `.mov` recording, device and performance information |
| Protocol | versioned and unpublished; the viewer's changelog refers to a separate protocol changelog |

**Alternative:** VNC4MPC, a module of the TheKikGen bootstrap, serves the screen over VNC *(community)*.
