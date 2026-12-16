# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Build the versioned Hugo reference and audit every internal hyperlink."""
import json
import re
import shutil
import subprocess
from pathlib import Path
from urllib.parse import urljoin, urlparse, unquote

from bs4 import BeautifulSoup

repo = "https://github.com/FredericCJ/go-defensive-coding-standard"
rules = json.loads(Path("docs/directives.json").read_text())
version = "v" + rules["version"]
download = f"{repo}/releases/download/{version}/gdcs-{version[1:]}"
root = Path("build/hugo")
shutil.rmtree(root, ignore_errors=True)
shutil.copytree("site", root)
for ext in ("png", "webp"):
    shutil.copy(Path("assets/gigagopher") / f"gigagopher.{ext}", root / "static")
(root / "data").mkdir()
shutil.copy("docs/directives.json", root / "data/rules.json")
pages = root / "content" / version
pages.mkdir(parents=True)


def page(name, title, text, group="Reference", **extra):
    meta = dict(title=title, group=group, **extra)
    (pages / (name + ".md")).write_text(json.dumps(meta) + "\n\n" + text + "\n")


def source(path):
    text = Path(path).read_text()
    text = re.sub(r'<p align="center">.*?</p>', "", text, flags=re.S)
    text = re.sub(r'<!--.*?-->', '', text, flags=re.S).strip()
    text = re.sub(r'^# .+?\n', '', text, count=1)
    return re.sub(r'\]\((?!#|https?://)([^)]+)\)', rf']({repo}/blob/{version}/\1)', text)


def standard():
    text = source("docs/standard.md")
    text = re.sub(r'<a id="[^"]+"></a>', '', text)
    for code in rules["chapters"]:
        text = text.replace(f'](#{code.lower()})', f'](../directives/?chapter={code})')
    return re.sub(r'^### ([A-Z]{3}-\d+) (.*)$',
                  lambda m: f'### [{m[1]}](../{m[1].lower()}/) {m[2]}', text, flags=re.M)


page("standard", "Go Defensive Coding Standard", standard())
page("directives", "Directive catalogue", "", catalogue=True)
page("adoption", "Adoption guide", source("README.md"), "Practice")
page("experiments", "Validation and experiment notes", source("docs/validation.md"), "Evidence")
for name, title in (("memory", "Memory measurements"), ("continuous", "Uninterrupted workload"),
                    ("lineage", "C standards crosswalk"),
                    ("security", "Security controls"), ("conformity", "Conformity and evidence")):
    page(name, title, source("docs/" + name + ".md"), "Practice" if name == "conformity" else "Evidence")
page("changes", "Changelog", source("CHANGELOG.md"))
assets = [("-gigagopher.tar.gz", "GigaGopher · SVG, PNG, WebP and JPEG XL"),
          (".pdf", "Standard · PDF"), ("-validation.pdf", "Validation report · PDF"),
          ("-config.tar.gz", "Configurations"), ("-directives.tar.gz", "JSON, schema and CSV"),
          ("-conformity.tar.gz", "Docker conformity kit"), ("-ci.tar.gz", "CI templates"),
          ("-experiments.tar.gz", "Experimental evidence"), ("-source.tar.gz", "Source"),
          (".spdx.jsonld", "SPDX 3.0.1 inventory")]
page("downloads", f"Downloads · {version}",
     f"[GitHub release]({repo}/releases/tag/{version}) · [Checksums]({download.rsplit('/',1)[0]}/SHA256SUMS)\n\n"
     + "\n".join(f"- [{title}]({download}{suffix})" for suffix, title in assets)
     + f"\n\n## Verify the release\n\nFrom a clone, run `gh release verify {version}` and "
       f"`gh release verify-asset {version} FILE` for each downloaded file. "
       "Compare the SHA-256 digest before extracting.")
origins = json.loads(Path("evidence/lineage/audit.json").read_text())["migration"]
controls = json.loads(Path("standard/controls.json").read_text())["controls"]
for d in rules["directives"]:
    related = [c["id"] for c in controls if d["id"] in c["directives"]]
    ancestry = origins[d["id"]]["provisions"]
    batteries = ", ".join(d["tests"])
    refs = [rules["references"][i] for i in d["references"]]
    page(d["id"].lower(), d["id"] + " · " + d["title"], f"""
**{d['level']} · {d['verification']}** — {d['section']}

{d['requirement']}

## Rationale

{d['rationale']}

## Examples

**Compliant** — {d['compliant']}

**Noncompliant** — {d['noncompliant']}

## Evidence

{d['evidence']}

{d['limitations']}

Related [experiment notes](../experiments/) · {batteries}. A related battery may exercise only part of this rule.

## Applicability

{d['applicability']}

**Deviations** — {d['deviations'].replace('-', ' ').capitalize()}.

## Assessment

{d['kind'].capitalize()} · {d['scope']} · {d['analysis']} · {', '.join(d['profiles'])}

Severity {d['risk']['severity']}, likelihood {d['risk']['likelihood']}, repair cost {d['risk']['remediation']}.

[C source comparison](../lineage/) · {', '.join(ancestry) or 'Go-specific or unmapped'}. Mappings document shared objectives and limits.

[Security controls](../security/) · {', '.join(related) or 'No direct link'}.

## References

""" + "\n".join(f"- [{r['title']}]({r['url']})" for r in refs), "Directive")

shutil.rmtree("public", ignore_errors=True)
subprocess.run(["hugo", "--source", root, "--destination", Path("public").resolve(),
                "--panicOnWarning"], check=True)
base = "/go-defensive-coding-standard/"
documents = {}
for file in Path("public").rglob("*.html"):
    documents[base + file.parent.relative_to("public").as_posix().strip(".") +
              ("/" if file.parent != Path("public") else "")] = BeautifulSoup(file.read_text(), "html.parser")
if len(documents[base + version + "/directives/"].select(".entry")) != len(rules["directives"]):
    raise ValueError("Incomplete catalogue")
for url, soup in documents.items():
    for tag in soup.select("a[href],link[rel=stylesheet],script[src],img[src],source[srcset]"):
        target = urlparse(urljoin(url, tag.get("href") or tag.get("src") or tag["srcset"]))
        if target.netloc:
            continue
        if target.path not in documents:
            if not Path("public", target.path.removeprefix(base)).is_file():
                raise ValueError((url, target.path))
        elif target.fragment and not documents[target.path].find(id=unquote(target.fragment)):
            raise ValueError((url, target.fragment))
print("Validated", len(documents), "HTML pages")
