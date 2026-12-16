# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

# Use from the root of an adopter checkout. Docker must be available.
set -eu
version=${GO_VERSION:-1.27.5}
case "$version" in 1.26.12|1.27.5) ;; *) exit 2;; esac
docker build --build-arg GO_VERSION="$version" -t "gdcs:$version" .
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
mask=
test ! -L .references || exit 2
if [ -d .references ]; then mask=--tmpfs=/src/.references:ro,noexec,nosuid,nodev; fi
docker run --rm --cap-drop ALL --security-opt no-new-privileges \
    --user "$(id -u):$(id -g)" --cpus 4 --memory 5g --pids-limit 1024 \
    -v "$PWD:/src:ro" $mask -v "$out:/out" "gdcs:$version" sh -ec '
    test ! -e /src/.references/private-canary
    python3 tools/test-profile.py
    python3 tools/check-go.py --report-dir /out "$@"
' gdcs "$@" || result=$?
mkdir -p "gdcs-reports/$version"
cp -R "$out/." "gdcs-reports/$version/"
exit "${result:-0}"
