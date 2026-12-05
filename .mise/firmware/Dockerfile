# Reads MPC update images (.img): Gen 1's with TheKikGen's mpcimg2, which mise
# can't install, and Gen 2's in entrypoint.sh. Run by the firmware:* tasks,
# with the image's folder mounted read-only at /in.
FROM debian:13-slim
RUN <<EOF
set -eu
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
  gcc libc6-dev liblzma-dev libssl-dev e2fsprogs xz-utils device-tree-compiler
rm -rf /var/lib/apt/lists/*
EOF
# The upstream repo has no licence, so the source is fetched here rather than
# kept in this repo.
ADD --checksum=sha256:e28fd9a2c1e4c760483e06dea31450f9d3d1e90cfb0c3604f3a1e66829853acc \
  https://raw.githubusercontent.com/TheKikGen/MPC-LiveXplore/6a9b8fde550e2df6498d574b57a0d5b4df99950f/imgmaker/mpcimg2.c \
  /src/mpcimg2.c
RUN gcc -O2 -w -o /usr/local/bin/mpcimg2 /src/mpcimg2.c -llzma -lcrypto
COPY entrypoint.sh /
ENTRYPOINT ["/entrypoint.sh"]
