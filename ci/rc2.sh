# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

# Called in the offline Linux reference image from the repository root.
set -eu
export GOWORK=off GOPROXY=off
cd tests/rc2
test "$(go env GOOS GOARCH CGO_ENABLED | paste -sd / -)" = linux/amd64/1
changed=$(gofmt1.26 -l testdata/*.go)
if [ -n "$changed" ]; then
    printf 'Run gofmt1.26 on %s\n' "$changed" >&2
    exit 1
fi
python3 run.py
