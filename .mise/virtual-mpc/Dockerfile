# A virtual MPC with its SSH set up the way the Developer Panel sets up the real
# one: its config files, an empty root password and shared host keys. Run by
# `mise run virtual-mpcs`, which runs its root filesystem read-only and
# mounts storage the way each model does.
FROM alpine:3.22 AS base
RUN <<EOF
set -eu
apk add --no-cache openssh
# Built into the image, so every virtual MPC has the same host keys, as MPCs do.
ssh-keygen -A
passwd -d root
mkdir -p /etc/ssh/sshd_config.d /data/ssh/sshd_config.d
touch /data/ssh/authorized_keys
chmod 600 /data/ssh/authorized_keys
EOF
COPY sshd_config /etc/ssh/sshd_config
COPY 00-user.conf 10-az0x.conf /etc/ssh/sshd_config.d/
COPY allow-access.conf /data/ssh/sshd_config.d/
COPY allow-access.conf /usr/share/virtual-mpc/
COPY entrypoint.sh /
ENTRYPOINT ["/entrypoint.sh"]

# Each generation's root filesystem has its own empty folders where storage is
# mounted. A model mounts only some of them; the others stay empty folders of
# the read-only root filesystem, as on the MPC.
FROM base AS gen1
RUN mkdir -p /sdcard /storage /storage-lower /synths

FROM base AS gen2
RUN mkdir -p /sdcard /storage /synths /nvme /content /factory
