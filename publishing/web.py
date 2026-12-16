# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Render the handbook with Hugo and inspect its generated internal links."""
from pathlib import Path
import json
import re
import shutil
import subprocess
from urllib.parse import urljoin, urlparse, unquote

from bs4 import BeautifulSoup

from handbook import BASE, MARKDOWN, REPO, fence, guide, handbook

rules = handbook()
version = "v" + rules["version"]
edition = rules["path"]
download = f"{REPO}/releases/download/{version}/gdcs-{version[1:]}"
root = Path("build/hugo")
shutil.rmtree(root, ignore_errors=True)
shutil.copytree("site", root)
assets = root / "static" / edition / "assets"
assets.mkdir(parents=True)
for file in (root / "static").iterdir():
    if not file.is_file():
        continue
    file.rename(assets / file.name)
for file in Path("build/fonts").iterdir():
    if file.suffix in (".woff2", ".md"):
        shutil.copy(file, assets)
for ext in ("png", "webp"):
    shutil.copy(Path("assets/gigagopher") / f"gigagopher.{ext}", assets)
(root / "data").mkdir()
pages = root / "content" / edition
pages.mkdir(parents=True)
rules["byid"] = {d["id"]: i for i, d in enumerate(rules["directives"])}
rules["samples"] = []


def excerpts(text, title):
    """Replace fences at their parsed boundaries. Render all code with one partial."""
    lines = text.splitlines(keepends=True)
    changes = []
    caption = title
    lead = None
    for token in MARKDOWN.parse(text):
        if token.type == "heading_open":
            caption = ""
            lead = None
        elif token.type == "inline" and not caption:
            caption = token.content
        elif token.type == "inline" and token.content.startswith("**") and token.content.endswith("**"):
            lead = token
        elif token.type == "fence":
            i = len(rules["samples"])
            if lead and lead.map[1] + 1 == token.map[0]:
                caption = lead.content[2:-2]
                changes.append((*lead.map, ""))
            rules["samples"].append(fence(token, caption))
            lead = None
            changes.append((*token.map, '{{< example ' + str(i) + ' >}}\n'))
    for start, end, replacement in reversed(changes):
        lines[start:end] = [replacement]
    return "".join(lines)


def page(name, title, text="", group="Reference", **extra):
    meta = dict(title=title, group=group, **extra)
    (pages / (name + ".md")).write_text(json.dumps(meta) + "\n\n" + excerpts(text, title) + "\n")


def source(path):
    text = Path(path).read_text()
    text = re.sub(r'<p align="center">.*?</p>', "", text, flags=re.S)
    text = re.sub(r'<!--.*?-->', '', text, flags=re.S).strip()
    text = re.sub(r'^# .+?\n', '', text, count=1)
    text = text.replace("https://fredericcj.github.io/go-defensive-coding-standard/" + version + "/", "../")
    text = re.sub(r'\]\(docs/(continuous|memory|conformity|security|lineage)\.md\)', r'](../\1/)', text)
    return re.sub(r'\]\((?!#|https?://|\.\./)([^)]+)\)', rf']({REPO}/blob/{version}/\1)', text)


intro = guide() + """
## Reading an entry

The requirement sets the obligation. Each worked pair illustrates a specific decision.
Read the marked lines with the notes below them. An excerpt may omit surrounding declarations.
The examples use invented inputs and review records. A test link indicates related work and
does not establish coverage. Risk and remediation estimates support planning.

"""
for code, ch in rules["chapters"].items():
    intro += f'## {code} · {ch["title"]}\n\n{ch["introduction"]}\n\n'
    intro += '{{< synopsis "' + code + '" >}}\n\n' + ch["example"] + "\n\n"
page("standard", "Go Defensive Coding Standard", intro)
page("directives", "Directive catalogue", catalogue=True)
page("adoption", "Adoption guide", source("README.md"), "Practice")
page("experiments", "Validation and experiment notes", source("docs/validation.md"), "Evidence")
for name, title in (("memory", "Memory measurements"), ("continuous", "Uninterrupted workload"),
                    ("lineage", "C standards crosswalk"), ("security", "Security controls"),
                    ("conformity", "Conformity and evidence")):
    page(name, title, source("docs/" + name + ".md"), "Practice" if name == "conformity" else "Evidence")
page("changes", "Changelog", source("CHANGELOG.md"))
files = [("-gigagopher.tar.gz", "GigaGopher · SVG, PNG, WebP and JPEG XL"),
         (".pdf", "Standard · PDF"), ("-validation.pdf", "Validation report · PDF"),
         ("-config.tar.gz", "Configurations"), ("-directives.tar.gz", "JSON, schema and CSV"),
         ("-conformity.tar.gz", "Docker conformity kit"), ("-ci.tar.gz", "CI templates"),
         ("-experiments.tar.gz", "Experimental evidence"), ("-source.tar.gz", "Source"),
         (".spdx.jsonld", "SPDX 3.0.1 inventory")]
page("downloads", f"Downloads · {version}",
     ("These are the published edition files. The redesigned PDFs are separate review proofs.\n\n"
      if rules["preview"] else "") +
     f"[GitHub release]({REPO}/releases/tag/{version}) · [Checksums]({download.rsplit('/',1)[0]}/SHA256SUMS)\n\n"
     + "\n".join(f"- [{title}]({download}{suffix})" for suffix, title in files)
     + f"\n\n## Verify the release\n\nFrom a clone, run `gh release verify {version}`"
     + f" and `gh release verify-asset {version} FILE`"
     + " for each downloaded file. Compare the SHA-256 digest before extracting.")
for i, d in enumerate(rules["directives"]):
    page(d["id"].lower(), d["id"] + " · " + d["title"], group="Directive", rule=True, position=i)

(root / "data/rules.json").write_text(json.dumps(rules))
shutil.rmtree("public", ignore_errors=True)
subprocess.run(["hugo", "--source", root, "--destination", Path("public").resolve(),
                "--panicOnWarning"], check=True)
documents = {}
for file in Path("public").rglob("*.html"):
    documents[BASE + file.parent.relative_to("public").as_posix().strip(".") +
              ("/" if file.parent != Path("public") else "")] = BeautifulSoup(file.read_text(), "html.parser")
if len(documents[BASE + edition + "/directives/"].select(".entry")) != len(rules["directives"]):
    raise ValueError("Incomplete catalogue")
for url, soup in documents.items():
    for tag in soup.select("a[href],link[rel=stylesheet],script[src],img[src],source[srcset]"):
        target = urlparse(urljoin(url, tag.get("href") or tag.get("src") or tag["srcset"]))
        if target.netloc:
            continue
        if target.path not in documents:
            if not Path("public", target.path.removeprefix(BASE)).is_file():
                raise ValueError((url, target.path))
        elif target.fragment and not documents[target.path].find(id=unquote(target.fragment)):
            raise ValueError((url, target.fragment))
print("Validated", len(documents), "HTML pages")
