#!/bin/sh
set -eu

# The Developer Panel is on.
/usr/sbin/sshd
exec sleep infinity
