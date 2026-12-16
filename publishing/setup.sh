# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

set -eu
mkdir -p build/bin
fetch() {
    curl -fLsS --retry 3 "$1" -o build/archive
    echo "$2  build/archive" | sha256sum -c -
}
fetch https://github.com/typst/typst/releases/download/v0.15.1/typst-x86_64-unknown-linux-musl.tar.xz a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c
tar -xf build/archive -C build/bin --strip-components=1 typst-x86_64-unknown-linux-musl/typst
fetch https://github.com/gohugoio/hugo/releases/download/v0.154.5/hugo_0.154.5_linux-amd64.tar.gz 99b2f2f3db3e65bbbdb5840bc5158e271975b17d152904bb750ebae3c2a2aecc
tar -xf build/archive -C build/bin hugo
fetch https://spdx.org/schema/3.0.1/spdx-json-schema.json 582c64e809d5b3ef9bd0c4de13a32391b47b0284a3e8d199569fb96f649234b1
mv build/archive build/spdx.schema.json
python3 -m pip install -r publishing/requirements.txt
python3 publishing/fonts.py
