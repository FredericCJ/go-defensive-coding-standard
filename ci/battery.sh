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
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
    --cpus "${GDCS_CPUS:-4}" --memory 5g --pids-limit 1024 \
    -v "$PWD:/src:ro" -v "$database:/db:ro" -e GOVULNDB=file:///db \
    -e GOMAXPROCS=4 "gdcs:$version" sh -ec '
    python3 tools/test-profile.py
    python3 tests/profile/run.py
    python3 standard/examples.py
    python3 tests/projects/versions.py
    python3 tests/projects/contrast.py
    python3 tests/projects/run.py --conformity "$@"
' gdcs $flag
