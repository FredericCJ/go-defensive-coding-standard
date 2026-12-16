# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Preserve immutable handbook URLs. Keep the current stable home for previews."""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

editions = {"v2.0.0": "bbd7b4fabfa78f3fe0d59f43c8bb72b6f7fdd696",
            "v2.0.1": "4535f14280b89af3c272a1473650e8db96c55969",
            "v3.0.0-rc.1": "8a828221a2e1dccc95f78215ecbb5a1059abe04a",
            "v3.0.0-rc.2": "f54e7a2554e4e676cd719f7e549dd5c655aa105b",
            "v3.0.0": "1b72ddc134a4473c9e329e0001225c0935083520"}
version = "v" + json.loads(Path("docs/directives.json").read_text())["version"]
public = Path("public")
base = "/go-defensive-coding-standard/"
for tag, commit in editions.items():
    actual = subprocess.check_output(["git", "rev-parse", tag + "^{commit}"], text=True).strip()
    if actual != commit:
        raise ValueError("Historical release mismatch")
    with tempfile.TemporaryDirectory() as tmp:
        archive = Path(tmp)
        files = ["site", "docs", "README.md", "CHANGELOG.md", "publishing/web.py"]
        if tag != "v2.0.0":
            files.append("assets/gigagopher")
        if tag.startswith("v3."):
            files += ["standard/controls.json", "evidence/lineage/audit.json"]
        data = subprocess.check_output(["git", "archive", commit, *files])
        subprocess.run(["tar", "-xC", tmp], input=data, check=True)
        subprocess.run([sys.executable, "publishing/web.py"], cwd=tmp, check=True)
        old = archive / "public"
        shutil.copytree(old / tag, public / tag)
        if tag == "v3.0.0":
            # Legacy editions share these unversioned files. Keep them frozen.
            for name in ("filter.js", "book.css", "gigagopher.png", "gigagopher.webp"):
                shutil.copy(old / name, public)
            shutil.copy(old / "index.html", "build/previous-home.html")
        if tag == "v3.0.0" and "-rc." in version:
            home = (old / "index.html").read_text()
            preview = f'<aside class="preview"><b>Release candidate</b> · <a href="{base}{version}/standard/">Explore GDCS {version}</a> · <a href="{base}{version}/experiments/">Read the evidence</a></aside>'
            home = home.replace("<main>", "<main>" + preview)
            if preview not in home or f"{base}{tag}/standard/" not in home:
                raise ValueError("Stable and preview links required")
            (public / "index.html").write_text(home)
    for page in ("downloads", "directives", "standard", "experiments"):
        if not (public / tag / page / "index.html").exists():
            raise ValueError(f"Missing {tag}/{page}")
