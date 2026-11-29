# Builds the Windows installers with NSIS, which mise can't install. Run by
# `mise run package:windows`, with the packages folder mounted at /out.
FROM debian:13-slim
RUN <<EOF
set -eu
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends nsis unzip
rm -rf /var/lib/apt/lists/*
EOF
COPY installer.nsi entrypoint.sh /
ENTRYPOINT ["/entrypoint.sh"]
