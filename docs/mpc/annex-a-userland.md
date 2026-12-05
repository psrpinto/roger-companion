# Annex A. Working on the device

## A.1 Userland

Both generations have the same userland: the same BusyBox version and applet links (except `losetup`, which on Gen 2 is util-linux's), and the same other tools.

The userland is **BusyBox 1.36.1** (`/usr/bin/busybox.nosuid`, linked from `/usr/bin/busybox` and `/bin/sh`). A setuid `/usr/bin/busybox.suid` provides only `login`, `passwd`, `ping`, `ping6`, `su`, `traceroute` and `vlock`.

**Applets** (`busybox --list` *(observed)*, 181). Each is linked in `/usr/bin`, except those marked † (in `/usr/sbin`), and `klogd` and `syslogd`, which have no link (systemd's journal replaces them).

```
[ [[ addgroup† adduser† ascii ash awk base32 basename blkid† bunzip2 bzcat bzip2
cat chattr chgrp chmod chown chroot† chvt clear cmp cp cpio crc32 cut date dc dd
deallocvt delgroup† deluser† depmod† df diff dirname dmesg dnsdomainname du
dumpkmap dumpleases echo egrep env expr false fbset† fdisk† fgrep find flock free
fsck† fstrim† fuser getopt getty† grep groups gunzip gzip head hexdump hostname
hwclock† id ifconfig† ifdown† ifup† insmod† ip† kill killall klogd less ln
loadfont† loadkmap† logger logname logread† losetup† ls lsmod lzcat md5sum mesg
microcom mkdir mkfifo mknod mkswap† mktemp modprobe† more mount mountpoint mv nc
netstat nohup nproc nslookup od openvt patch pgrep pidof pivot_root† printf ps
pwd rdate† readlink realpath reboot† renice reset resize rev rfkill† rm rmdir
rmmod† route† run-parts sed seq setconsole† setsid sh sha1sum sha256sum shuf
sleep sort start-stop-daemon† stat strings stty sulogin† swapoff† swapon†
switch_root† sync sysctl† syslogd tail tar tee telnet test tftp time top touch tr
true ts tty udhcpc† udhcpd† umount uname uniq unlink unzip uptime users usleep vi
watch wc wget which who whoami xargs xzcat yes zcat
```

| | Tools |
|---|---|
| Also available | `scp`, `ssh`, `ssh-keygen` (OpenSSH), `zstd`, `openssl`, `systemctl`, `hostnamectl` |
| Not available | `rsync`, `python3`, `curl`, `bash`, `xz` (only `xzcat`), `zip` (only `unzip`), `truncate`, `ss` |

## A.2 Differences from GNU and BSD tools

| Need | Use |
|---|---|
| First lines | `head -n 20`, not `head -20` |
| First bytes | `dd bs=1 count=N`; `head -c` is not supported |
| Process list | plain `ps`; there is no `-o` |
| Hex dump | `hexdump -C`; `od` has no `-A` |
| File details | `stat -c '%a %u %g %Y %s %n'`; with `find … -exec stat -c … {} +` a whole tree lists in seconds *(observed)* |
| Listening ports | read `/proc/net/tcp*` and `/proc/net/udp*`, and map socket inodes to processes through `/proc/<pid>/fd` |

`less` has no colour support, so `/etc/profile.d/systemd-pager.sh` empties `SYSTEMD_PAGER`.

Walking a large removable drive takes minutes *(observed)*: limit commands to the internal areas or use `-maxdepth`.

## A.3 Read-only inspection commands

```sh
cat /etc/os-release /etc/version /etc/az0x-release          # system and build
cat /sys/firmware/devicetree/base/inmusic,product-code; echo # model
cat /proc/mounts; df -h                                       # storage
sshd -T | grep -iE 'auth|permit|authorizedkeys|subsystem'     # effective SSH settings
systemctl list-units --type=service                           # services
strings /usr/bin/MPC | grep -m3 -E '^3\.[0-9]+\.[0-9]+'       # application version
ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub              # host key fingerprint
```
