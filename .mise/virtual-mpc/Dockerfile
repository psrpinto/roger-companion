# A virtual MPC with its SSH set up the way the Developer Panel sets up the real
# one: its config files, an empty root password and shared host keys. Run by
# `mise run dev:virtual-mpcs`, which mounts its storage the way the MPC does.
FROM alpine:3.22
RUN <<EOF
set -eu
apk add --no-cache openssh
# Built into the image, so every virtual MPC has the same host keys, as MPCs seem to.
ssh-keygen -A
passwd -d root
mkdir -p /etc/ssh/sshd_config.d /data/ssh/sshd_config.d
touch /data/ssh/authorized_keys
chmod 600 /data/ssh/authorized_keys
# The internal storage, where projects, samples and plugins go. It's a volume
# (see dev:virtual-mpcs), which Docker fills from here when it's new.
mkdir -p /sdcard/Synths
EOF
COPY sshd_config /etc/ssh/sshd_config
COPY 00-user.conf 10-az0x.conf /etc/ssh/sshd_config.d/
COPY allow-access.conf /data/ssh/sshd_config.d/
COPY allow-access.conf /usr/share/virtual-mpc/
COPY entrypoint.sh /
ENTRYPOINT ["/entrypoint.sh"]
