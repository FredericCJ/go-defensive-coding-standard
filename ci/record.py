# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Run a complete Docker study with an identified local vulnerability database archive."""
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inputs():
    files = ["Dockerfile", ".dockerignore", ".editorconfig", ".golangci.yml", ".gitattributes",
             "standard/examples.py", "docs/standard.md", "docs/project.example.json",
             "docs/directives.json", "ci/battery.sh", "ci/rc2.sh", "standard/controls.json",
             "docs/project.schema.json", "docs/evidence.schema.json"]
    files += ["tools/" + n for n in ("check-go.py", "diagnostics.py", "gdcscheck.go.in",
              "test-profile.py", "toolchain.json", "conformity.py", "security.py")]
    for group in ("profile", "projects", "security", "conformity", "rc2", "analyzer"):
        files += [str(p) for p in Path("tests", group).rglob("*")
                  if p.is_file() and "__pycache__" not in p.parts]
    return {f: digest(Path(f)) for f in sorted(files)}


def collect(go, archive):
    if go not in json.loads(Path("tools/toolchain.json").read_text())["go"]:
        raise ValueError("Unknown compiler")
    record = {"SPDX-FileCopyrightText": "2026 FredericCJ", "SPDX-License-Identifier": "MPL-2.0",
              "compiler": go, "platform": "linux/amd64", "sha256": inputs(),
              "started": datetime.now(timezone.utc).isoformat(), "database": digest(archive)}
    with tempfile.TemporaryDirectory() as tmp:
        subprocess.run(["unzip", "-q", archive, "-d", tmp], check=True)
        Path(tmp).chmod(0o755)  # the unprivileged image user needs read access
        record["databaseModified"] = json.loads(Path(tmp, "index/db.json").read_text())["modified"]
        run = subprocess.run(["sh", "ci/battery.sh", go, "release"], text=True, stdout=subprocess.PIPE,
                             stderr=subprocess.STDOUT, env={**os.environ, "GDCS_DB": tmp})
        print(run.stdout, flush=True)
        run.check_returncode()
    if record["sha256"] != inputs():
        raise ValueError("Source changed during measurement")
    record["finished"] = datetime.now(timezone.utc).isoformat()
    lines = run.stdout.splitlines()
    record["output"] = lines[next(i for i, s in enumerate(lines) if s.startswith(f"Go {go} ")):]
    Path(f"evidence/release-{go}.json").write_text(json.dumps(record, indent=2) + "\n")


if __name__ == "__main__":
    collect(sys.argv[1], Path(sys.argv[2]))
