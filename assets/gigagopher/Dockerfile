# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

# Pinned Linux amd64 image for the offline GigaGopher rendering steps.
# The dated archive retains signed indexes after their normal expiry.
FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0
RUN rm /etc/apt/sources.list.d/debian.sources && \
    echo 'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261130T000000Z trixie main' > /etc/apt/sources.list && \
    apt-get update && \
    apt-get install -y --no-install-recommends libjxl-tools webp optipng imagemagick && \
    rm -rf /var/lib/apt/lists/*
ADD --checksum=sha256:e2a3e1fd663fe4d1bb9569b8080dd86115194a47cdf3462c98bdcb2f1c453bb8 https://github.com/linebender/resvg/releases/download/v0.51.0/resvg-linux-x86_64.tar.gz /tmp/resvg.tar.gz
RUN tar -xzC /usr/local/bin -f /tmp/resvg.tar.gz resvg && rm /tmp/resvg.tar.gz
