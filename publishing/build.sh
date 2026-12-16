# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

set -eu
export PATH="$PWD/build/bin:$PATH"
python3 ci/private.py
reuse lint
python3 tools/generate.py --check
python3 tools/lineage.py --check
python3 ci/memory.py --verify
python3 ci/continuous.py --verify
python3 ci/inventory.py
python3 standard/tests.py
python3 ci/evidence.py
python3 publishing/web.py
python3 publishing/editions.py
python3 publishing/audit.py
python3 publishing/print.py
python3 publishing/bundle.py
(cd dist && sha256sum -c SHA256SUMS)
