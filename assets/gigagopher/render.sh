#!/bin/sh
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

# Render the vector master in a fixed Linux amd64 toolchain. Requires Docker BuildKit.
set -eu
cd "$(dirname "$0")"
test -f gigagopher.svg
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

# The dated archive retains signed indexes after their normal expiry.
image=$(docker build --platform linux/amd64 -q - <<'DOCKERFILE'
FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0
RUN rm /etc/apt/sources.list.d/debian.sources && \
    echo 'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261130T000000Z trixie main' > /etc/apt/sources.list && \
    apt-get update && \
    apt-get install -y --no-install-recommends libjxl-tools webp optipng imagemagick && \
    rm -rf /var/lib/apt/lists/*
ADD --checksum=sha256:e2a3e1fd663fe4d1bb9569b8080dd86115194a47cdf3462c98bdcb2f1c453bb8 https://github.com/linebender/resvg/releases/download/v0.51.0/resvg-linux-x86_64.tar.gz /tmp/resvg.tar.gz
RUN tar -xzC /usr/local/bin -f /tmp/resvg.tar.gz resvg && rm /tmp/resvg.tar.gz
DOCKERFILE
)

docker run --rm -i --platform linux/amd64 --network none --cap-drop ALL \
    --security-opt no-new-privileges --read-only --tmpfs /tmp \
    --user "$(id -u):$(id -g)" -w /output \
    -v "$PWD/gigagopher.svg:/master.svg:ro" -v "$stage:/output" "$image" sh -eu <<'RENDER'
resvg --width 2048 /master.svg master.png
optipng -quiet -o2 -out gigagopher.png master.png
cwebp -quiet -z 9 -exact master.png -o gigagopher.webp
cjxl --quiet -d 0 --keep_invisible=1 -e 8 master.png gigagopher.jxl

# Compare every RGBA byte, including the hidden colors of transparent pixels.
dwebp -quiet gigagopher.webp -o webp.png
djxl --quiet gigagopher.jxl jxl.png
magick master.png -depth 8 rgba:reference.rgba
for png in gigagopher.png webp.png jxl.png; do
    test "$(magick identify -format '%wx%h' "$png")" = 2048x2048
    magick "$png" -depth 8 rgba:decoded.rgba
    cmp reference.rgba decoded.rgba
done
echo "Verified all three lossless renditions. Reference RGBA SHA-256"
sha256sum reference.rgba
RENDER

for ext in png webp jxl; do
    mv "$stage/gigagopher.$ext" .
done
