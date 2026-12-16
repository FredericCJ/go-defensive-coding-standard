# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Build deterministic archives and an SPDX 3.0.1 inventory from the Git index."""
from datetime import datetime, timezone
import gzip
import hashlib
import io
import json
from pathlib import Path
import re
import shutil
import subprocess
import tarfile

import jsonschema

out = Path("dist")
version = json.loads(Path("docs/directives.json").read_text())["version"]
if "-rc." not in version:
    source_audit = json.loads(Path("standard/lineage.json").read_text())
    import sys
    sys.path.insert(0, str(Path("tools").resolve()))
    import lineage
    lineage.check_review(source_audit, lineage.read_json(Path("docs/directives.json")))
    if any(row["status"] not in {"publisher-edition", "primary-crosscheck"}
           for row in source_audit["sources"].values()) or any(
            row["disposition"] == "gap" for row in source_audit["provisions"]):
        raise ValueError("Stable publication requires completed primary review and gap resolution")
if not re.fullmatch(r'\d+\.\d+\.\d+(?:-rc\.[1-9]\d*)?', version) or f"## [{version}] - " not in Path("CHANGELOG.md").read_text():
    raise ValueError("Invalid release or missing changelog")
prefix = f"gdcs-{version}"
repo = "https://github.com/FredericCJ/go-defensive-coding-standard"
sha = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
stamp = int(subprocess.check_output(["git", "log", "-1", "--format=%ct"]))
paths = sorted(subprocess.check_output(["git", "ls-files", "-z"], text=True).strip("\0").split("\0"))
config = [".editorconfig", ".gitattributes", ".golangci.yml"]
scripts = ["tools/diagnostics.py", "tools/test-profile.py", "tools/check-go.py", "tools/toolchain.json"]
scripts += ["tools/security.py", "tools/conformity.py", "tools/gdcscheck.go.in",
            "standard/controls.json", "docs/directives.json", "docs/project.example.json"]
contracts = ["docs/project.schema.json", "docs/evidence.schema.json", "docs/project.example.json",
             "docs/conformity.md", "docs/enforcement.csv"]
# Keep study-only modules outside a consumer's application inventory.
fixtures = [p for p in paths if p.startswith("tests/") and not p.startswith("tests/memory/continuous/")]
if any(p.endswith("/go.mod") and "/testdata/" not in p for p in fixtures):
    raise ValueError("Unexpected active module in adopter kit")
groups = {
    "source": paths,
    "gigagopher": ["assets/gigagopher/"],
    "config": config + contracts + ["docs/deviations.csv", "docs/review.md"],
    "directives": contracts + ["standard/illustrations/", "publishing/illustration.yaml",
                               "standard/lineage.json", "standard/controls.json", "docs/lineage.md",
                               "docs/security.md", "evidence/lineage/audit.json", "evidence/lineage/review.json"] + ["docs/" + x for x in ["directives.json", "schema.json", "rules.csv", "standard.md"]],
    "conformity": config + contracts + scripts + ["ci/memory.py", "Dockerfile", ".dockerignore", "ci/battery.sh", "ci/rc2.sh", "standard/examples.py", "docs/standard.md"] + fixtures,
    "ci": ["ci/adopt.sh", "ci/github-go.yml", "ci/gitlab-go.yml"],
    "experiments": config + scripts + contracts + ["standard/illustrations/", "ci/illustrations.py",
                    "Dockerfile", ".dockerignore", "ci/memory.py", "ci/continuous.py", "ci/inventory.py", "docs/continuous.md", "ci/record.py", "ci/evidence.py",
                    "tools/lineage.py", "standard/lineage.json", "docs/lineage.md", "docs/memory.md",
                    "docs/security.md", "docs/validation-v2.md", "evidence/", "tests/", "docs/validation.md", "ci/battery.sh", "ci/rc2.sh", "standard/examples.py", "docs/standard.md"],
}


def digest(file):
    return hashlib.sha256(file.read_bytes()).hexdigest()


def archive(group, items):
    names = {"LICENSE", "README.md", "assets/gigagopher/gigagopher.png", "assets/gigagopher/gigagopher.svg", "REUSE.toml", "LICENSES/MPL-2.0.txt"}
    for item in items:
        if item.endswith("/"):
            names.update(p for p in paths if p.startswith(item))
        else:
            names.add(item)
    with (out / f"{prefix}-{group}.tar.gz").open("wb") as stream:
        with gzip.GzipFile(fileobj=stream, filename="", mode="wb", mtime=0) as zipped:
            with tarfile.open(fileobj=zipped, mode="w") as tar:
                for name in sorted(names):
                    path = Path(name)
                    data = path.read_bytes()
                    entry = tarfile.TarInfo(name)
                    entry.size, entry.mtime = len(data), stamp
                    entry.mode = 0o755 if path.stat().st_mode & 0o111 else 0o644
                    tar.addfile(entry, io.BytesIO(data))
    return sorted(names)


shutil.rmtree(out, ignore_errors=True)
out.mkdir()
members = {f"{prefix}-{g}.tar.gz": archive(g, names) for g, names in groups.items()}
for suffix in ("", "-validation"):
    shutil.copyfile(f"build/{prefix}{suffix}.pdf", out / f"{prefix}{suffix}.pdf")

namespace = f"{repo}/commit/{sha}#"
graph = []


def node(kind, key, **fields):
    uri = namespace + key
    graph.append(dict(type=kind, spdxId=uri, creationInfo="_:creation", **fields))
    return uri


def link(source, relation, targets):
    if targets:
        node("Relationship", f"rel-{len(graph)}", **{"from": source},
             relationshipType=relation, to=targets)


graph.append({"@id": "_:creation", "type": "CreationInfo", "specVersion": "3.0.1",
              "created": datetime.fromtimestamp(stamp, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
              "createdBy": [namespace + "owner"]})
person = node("Person", "owner", name="FredericCJ")
project = node("software_Package", "gdcs", name="Go Defensive Coding Standard",
               software_packageVersion=version, software_homePage=repo,
               software_sourceInfo=f"Git commit {sha}", originatedBy=[person])
licenses = {}


def declare(subject, expr):
    if expr not in licenses:
        licenses[expr] = node("simplelicensing_LicenseExpression", f"license-{len(licenses)}",
                              simplelicensing_licenseExpression=expr)
    link(subject, "hasDeclaredLicense", [licenses[expr]])


declare(project, "MPL-2.0")
files = {}
for path in [Path(p) for p in paths] + sorted(out.iterdir()):
    uri = node("software_File", f"file-{len(files)}", name=str(path), software_fileKind="file",
               verifiedUsing=[dict(type="Hash", algorithm="sha256", hashValue=digest(path))])
    files[str(path)] = uri
    if path.parent == out:
        link(project, "hasDistributionArtifact", [uri])
        link(uri, "contains", [files[p] for p in members.get(path.name, [])])
link(project, "contains", [files[p] for p in paths])
pins = json.loads(Path("tools/toolchain.json").read_text())
tools = [("Go", v, "BSD-3-Clause") for v in pins["go"]]
tools.extend([("golangci-lint", pins["golangci-lint"], "GPL-3.0-only"),
              ("golang.org/x/vuln", pins["govulncheck"], "BSD-3-Clause"),
              ("golang.org/x/tools", pins["goimports"], "BSD-3-Clause"),
              ("golang.org/x/mod", "v0.44.0", "BSD-3-Clause"),
              ("golang.org/x/sync", "v0.25.0", "BSD-3-Clause"),
              ("EditorConfig", "0.17.1", "PSF-2.0"),
              ("Hugo", "0.154.5", "Apache-2.0"), ("Typst", "0.15.1", "Apache-2.0")])
for line in Path("publishing/requirements.txt").read_text().splitlines():
    if "==" in line:
        name, pin = line.split("==")
        tools.append((name, pin, {"Pygments": "BSD-2-Clause", "pypdf": "BSD-3-Clause", "PyYAML": "MIT", "jsonschema": "MIT", "reuse": "Apache-2.0 AND CC0-1.0 AND CC-BY-SA-4.0 AND GPL-3.0-or-later",
                                  "beautifulsoup4": "MIT", "markdown-it-py": "MIT"}[name]))
for i, (name, pin, license_id) in enumerate(tools):
    tool = node("software_Package", f"tool-{i}", name=name, software_packageVersion=pin)
    link(project, "usesTool", [tool])
    declare(tool, license_id)
for v, digest_id in re.findall(r"FROM golang:([\w.-]+)@sha256:([a-f0-9]+)", Path("Dockerfile").read_text()):
    image = node("software_Package", f"image-{v}", name="docker.io/library/golang",
                 software_packageVersion=v, verifiedUsing=[dict(type="Hash", algorithm="sha256", hashValue=digest_id)])
    link(project, "testedOn", [image])
for family, lock in json.loads(Path("publishing/fonts.json").read_text()).items():
    font = node("software_Package", family, name=family, software_packageVersion=lock["revision"],
                software_homePage="https://github.com/adobe-fonts/" + lock["repo"])
    declare(font, "OFL-1.1")
    for suffix in ("", "-validation"):
        link(files[f"dist/{prefix}{suffix}.pdf"], "contains", [font])
profiles = ["core", "software", "simpleLicensing"]
bom = node("software_Sbom", "sbom", name=prefix, rootElement=[project],
           profileConformance=profiles, software_sbomType=["source", "build"],
           comment="Source files, release payloads and direct tools. Embedded fonts retain their own licenses. Tool binaries and base images are not redistributed. Excludes this inventory and its checksum file.",
           element=[g["spdxId"] for g in graph[1:]])
node("SpdxDocument", "document", rootElement=[bom], profileConformance=profiles,
     element=[g["spdxId"] for g in graph[1:]])
document = {"@context": "https://spdx.org/rdf/3.0.1/spdx-context.jsonld", "@graph": graph}
schema = json.loads(Path("build/spdx.schema.json").read_text())
jsonschema.Draft202012Validator(schema).validate(document)
(out / f"{prefix}.spdx.jsonld").write_text(json.dumps(document, indent=2) + "\n")
(out / "SHA256SUMS").write_text("".join(f"{digest(p)}  {p.name}\n" for p in sorted(out.iterdir())))
print("Validated SPDX 3.0.1 inventory", len(files), "files and", len(tools), "direct tools")
