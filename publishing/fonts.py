# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Fetch the same Adobe static faces for both publications, never at read time."""
import hashlib
import json
from pathlib import Path
import subprocess

root = Path("build/fonts")
root.mkdir(parents=True, exist_ok=True)
for family in json.loads(Path("publishing/fonts.json").read_text()).values():
    base = "https://raw.githubusercontent.com/adobe-fonts/{repo}/{revision}/".format(**family)
    for filename, expected in family["files"].items():
        path = root / filename
        if path.is_file() and hashlib.sha256(path.read_bytes()).hexdigest() == expected:
            continue
        remote = ("LICENSE.md" if filename.endswith(".md") else
                  ("WOFF2/" if filename.endswith(".woff2") else "") + "OTF/" + filename)
        data = subprocess.check_output(["curl", "-fsSL", "--retry", "3", base + remote])
        if hashlib.sha256(data).hexdigest() != expected:
            raise ValueError("Font checksum mismatch for " + filename)
        path.write_bytes(data)
