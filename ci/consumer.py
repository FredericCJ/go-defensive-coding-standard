# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Install the adopter bundles in a clean temporary repo and run the GitLab job."""
import json
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile

import yaml

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    for name in ("config", "conformity", "ci"):
        bundle, = Path("dist").glob(f"*-{name}.tar.gz")
        with tarfile.open(bundle) as archive:
            archive.extractall(tmp, filter="data")
    (root / ".gdcs.json").write_bytes((root / "docs/project.example.json").read_bytes())
    path = root / "tests/projects/testdata/count"
    for src in path.glob("*"):
        (root / src.name).write_bytes(src.read_bytes())
    for args in (["init", "-q", "-b", "main"], ["add", "."]):
        subprocess.run(["git", *args], cwd=root, check=True)
    job = yaml.safe_load((root / "ci/gitlab-go.yml").read_text())["go-standard"]
    versions = job["parallel"]["matrix"][0]["GO_VERSION"]
    if job["script"] != ["sh ci/adopt.sh"] or versions != ["1.26.12", "1.27.5"]:
        raise ValueError("Unrecognized GitLab job")
    for version in versions:
        subprocess.run(["sh", "-ec", job["script"][0]], cwd=root, check=True,
                       env={**os.environ, "GO_VERSION": version})
        status = json.loads((root / "gdcs-reports" / version / "summary.json").read_text())
        if status["status"] != "passed" or status["go"] != version or not status["modules"]:
            raise ValueError(status)
        gap = json.loads((root / "gdcs-reports" / version / "security-gaps.json").read_text())
        if gap["counts"]["missing"] != 284 or status["assessment"] != "checks":
            raise ValueError("Conformity and gap results must remain independent")
        print("PASS clean adopter", version)
