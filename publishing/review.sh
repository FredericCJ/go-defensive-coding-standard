# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

# Run after publishing/build.sh. The PR archive contains only public outputs.
set -eu
url=https://github.com/FredericCJ/go-defensive-coding-standard/releases/download/v3.0.0
if ! test -f build/previous.pdf; then
    curl -fsSL --retry 3 "$url/gdcs-3.0.0.pdf" -o build/previous.pdf
fi
python3 publishing/proof.py
python3 publishing/screens.py
mkdir -p build/review/site
rm -rf build/review/site/go-defensive-coding-standard
cp -r public build/review/site/go-defensive-coding-standard
cp build/fonts/*LICENSE.md build/review/
(cd build/review && find . -type f ! -name SHA256SUMS -print0 | LC_ALL=C sort -z | xargs -0 sha256sum > SHA256SUMS)
