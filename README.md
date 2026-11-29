# Roger

## Install

### macOS

Download for [Apple silicon](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-macos-arm64.dmg) or [Intel](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-macos-amd64.dmg) (macOS 13 or later), and drag the app to Applications. Keep it there, or it can't update itself.

The app isn't signed with a paid Apple certificate, so macOS blocks it the first time you open it. Click **Done**, then go to **System Settings › Privacy & Security** and click **Open Anyway**. You only do this once.

### Windows

Download for [x64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-windows-amd64.zip) or [Arm](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-windows-arm64.zip) (Windows 10 or later), and extract it to a folder you can write to without being an administrator, such as `%LOCALAPPDATA%\Programs`. In Program Files it can't update itself.

The app isn't signed, so the first time you open it Windows shows **Windows protected your PC**. Click **More info**, then **Run anyway**. You only do this once.

### Linux

Download for [x86_64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-linux-amd64.tar.xz) or [aarch64](https://github.com/psrpinto/roger-companion/releases/latest/download/Roger-linux-arm64.tar.xz), extract it, and run `make user-install`. With `sudo make install` it can't update itself.
