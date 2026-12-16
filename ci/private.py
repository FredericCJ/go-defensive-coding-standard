# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Reject accidental staging of private material or links escaping an archive."""
from pathlib import Path
import subprocess

paths = subprocess.check_output(["git", "ls-files", "-z"], text=True).split("\0")
for name in filter(None, paths):
    path = Path(name)
    if (".references" in path.parts or path.is_symlink() or
            path.suffix.lower() in {".pdf", ".docx", ".zip"} or
            path.name in {"identity_inspection.json", "metadata.json"}):
        raise SystemExit(f"Review private or unexpected archive input: {name}")
    if b"/mnt/wd-red-" + b"6tb-1/" in path.read_bytes():
        raise SystemExit(f"Private source location in {name}")
subprocess.run(["git", "check-ignore", "--no-index", "-q", ".references/coding/test"], check=True)
