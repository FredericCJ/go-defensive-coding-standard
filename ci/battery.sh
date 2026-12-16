# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

# Invoke once per compiler. Download the database outside the isolated test.
set -eu
version=${1:?specify a pinned Go version}
mode=${2:-smoke}
case "$version" in 1.26.12|1.27.5) ;; *) exit 2;; esac
case "$mode" in smoke) flag=;; release) flag=--release;; *) exit 2;; esac
database=${GDCS_DB:-"$PWD/build/db-$version"}
if [ -z "${GDCS_DB:-}" ]; then
    mkdir -p build
    zip=build/vulndb-$version.zip
    curl -fsSL --retry 3 https://vuln.go.dev/vulndb.zip -o "$zip"
    sha256sum "$zip"
    rm -rf "$database"
    unzip -q "$zip" -d "$database"
fi
test -s "$database/index/db.json"
cat "$database/index/db.json"
docker build --platform linux/amd64 --build-arg "GO_VERSION=$version" -t "gdcs:$version" .
mask=
test ! -L .references || exit 2
if [ -d .references ]; then mask=--tmpfs=/src/.references:ro,noexec,nosuid,nodev; fi
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
    ${GDCS_CPUSET:+--cpuset-cpus="$GDCS_CPUSET"} --cpus "${GDCS_CPUS:-4}" --memory 5g --pids-limit 1024 \
    -v "$PWD:/src:ro" $mask -v "$database:/db:ro" -e GOVULNDB=file:///db \
    -e GOMAXPROCS=4 "gdcs:$version" sh -ec '
    test ! -e /src/.references/private-canary
    python3 tools/test-profile.py
    python3 tests/profile/run.py
    python3 standard/examples.py
    python3 tests/projects/versions.py
    python3 tests/projects/contrast.py
    python3 tests/projects/run.py --conformity "$@"
    python3 tests/security/run.py
    python3 tests/conformity/run.py
    python3 tests/analyzer/run.py
    sh ci/rc2.sh
' gdcs $flag
