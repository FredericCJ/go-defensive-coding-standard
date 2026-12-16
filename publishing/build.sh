# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

set -eu
export PATH="$PWD/build/bin:$PATH"
reuse lint
python3 tools/generate.py --check
python3 standard/tests.py
python3 ci/evidence.py
python3 publishing/web.py
python3 publishing/print.py
python3 publishing/bundle.py
(cd dist && sha256sum -c SHA256SUMS)
