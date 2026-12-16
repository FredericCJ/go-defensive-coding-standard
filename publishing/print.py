# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Render the same classified directives and worked examples in two A4 books."""
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import subprocess

from pypdf import PdfReader

from handbook import MARKDOWN, REPO, guide, handbook, fence

model = handbook()
version = model["version"]
epoch = subprocess.check_output(["git", "log", "-1", "--format=%ct"], text=True).strip()


def q(value):
    return json.dumps(value, ensure_ascii=False)


def inline(token):
    out = []
    for item in token.children or []:
        if item.type == "text" and not item.content:
            continue
        if item.type == "text":
            out.append("#text(" + q(item.content) + ")")
        elif item.type == "code_inline":
            out.append("#raw(" + q(item.content) + ")")
        elif item.type == "link_open":
            url = item.attrGet("href")
            if not url.startswith("https://"):
                url = f"{REPO}/blob/v{version}/" + url
            out.append("#link(" + q(url) + ")[")
        elif item.type in ("strong_open", "em_open"):
            out.append("#strong[")
        elif item.type.endswith("_close"):
            out.append("]")
        elif item.type in ("softbreak", "hardbreak"):
            out.append(" ")
        else:
            raise ValueError(item)
    return "".join(out)


def printable(ex):
    """Expand tabs across token boundaries, preserving the GDCS eight-column stops."""
    for row in ex["rows"]:
        width = 0
        parts = []
        for category, value in row["tokens"]:
            display = (" " * width + value).expandtabs(8)[width:]
            width += len(display)
            parts.append((category, display))
        row["tokens"] = parts
    return ex


def convert(source, caption):
    output, table = [], []
    tag, cols, listing, number = "", 0, False, None
    for t in MARKDOWN.parse(source):
        if t.type == "table_open":
            table, cols = [], 0
        if t.type == "th_open":
            cols += 1
        if t.type == "table_close":
            output.append(f"#gridtable({cols}, " + ",".join(table) + ")")
        if t.type == "ordered_list_open":
            number = 0
        if t.type == "ordered_list_close":
            number = None
        if t.type == "list_item_open":
            if number is not None:
                number += 1
            listing = True
        if t.type == "list_item_close":
            listing = False
        if t.type.endswith("_open"):
            tag = t.tag
        if t.type == "inline":
            body = inline(t)
            if tag == "h1":
                continue
            if tag in ("th", "td"):
                table.append("[" + body + "]")
            elif tag in ("h2", "h3", "h4"):
                caption = t.content
                output.append(f"#heading(level: {min(int(tag[1]), 3)})[{body}]")
            elif listing:
                marker = "•"
                if number is not None:
                    marker = str(number) + "."
                output.append(f"#item({q(marker)})[" + body + "]")
            else:
                output.append(body)
        elif t.type == "fence":
            ex = printable(fence(t, caption))
            for i in range(0, len(ex["rows"]), 28):
                piece = dict(ex, rows=ex["rows"][i:i + 28])
                if i:
                    piece["caption"] += " (continued)"
                output.append(f"#sample(json(bytes({q(q(piece))})))")
    return "\n\n".join(output)


def standard():
    output = ['#chapter("Using the handbook")',
              "The highlighted lines isolate the decision in each worked pair. "
              "Each example illustrates one property under the stated assumptions. "
              "Configuration and review records are illustrative. The validation report "
              "identifies the experiments that were actually run.", convert(guide(), "Reference checks")]
    index = {d["id"]: i for i, d in enumerate(model["directives"])}
    for code, chapter in model["chapters"].items():
        output += [f'#chapter({q(code + "  ·  " + chapter["title"])})',
                   f'#text({q(chapter["introduction"])})']
        cells = ['#gridtable((57pt, 1fr, 70pt, 76pt, 34pt), [ID], [Directive], [Level], [Verification], [Page],']
        for key in chapter["ids"]:
            d = model["directives"][index[key]]
            cells.append(f'..lookup({q(key)}, {q(d["title"])}, ({q(d["level"])}, {q(d["verification"])})),')
        output.append("\n".join(cells) + ")")
        sample = chapter["example"]
        caption = sample.splitlines()[0].strip("*")
        output.append(convert(sample.split("\n\n", 1)[1], caption))
        for key in chapter["ids"]:
            output.append(f"#entry(rules.at({index[key]}))")
    output += ['#chapter("Directive index")', '#columns(2, gutter: 18pt)[']
    for d in sorted(model["directives"], key=lambda x: x["title"].lower()):
        key = d["id"]
        output.append(f'#block(breakable: false, spacing: 7pt)[#link(<{key}>)['
                      f'#text(size: 10pt, {q(d["title"])}) #h(1fr) #text(size: 9pt, weight: 600, "{key}")'
                      f' #box(width: 18pt, align(right, context text(size: 9pt, str(counter(page).at(<{key}>).first()))))]]')
    output += [']', '#chapter("Experiment index")',
               'These identifiers link to the related study areas in the validation report. '
               'They indicate the scope of the evidence. A related experiment may cover only one clause.']
    for key, name in model["batteries"].items():
        output.append(f'#block(spacing: 7pt)[*{key}* #h(5pt) #text({q(name)})] <{key}>')
    output.append('#chapter("References")')
    for key, ref in model["references"].items():
        output.append(f'#block(spacing: 7pt)[*{key}* #h(5pt) #link({q(ref["url"])})[{inline_text(ref["title"])}]] <ref{key}>')
    return "\n\n".join(output)


def inline_text(value):
    return f"#text({q(value)})"


def validation():
    source = Path("docs/validation.md").read_text()
    parts = source.split("## B01", 1)
    findings, conclusion = parts[1].split("## Conclusions")
    output = []
    for name, body in [
        ("Study design", parts[0]), ("Observations by battery", "## B01" + findings),
        ("Service and supply-chain experiments", Path("docs/security.md").read_text()),
        ("Allocation, retention and garbage collection", Path("docs/memory.md").read_text()),
        ("Uninterrupted workload measurements", Path("docs/continuous.md").read_text()),
        ("Conclusions", conclusion),
    ]:
        output += [f'#chapter({q(name)})', convert(body, name)]
    return "\n\n".join(output)


for d in model["directives"]:
    for example in d["examples"]:
        printable(example)
Path("build/entries.json").write_text(q(model["directives"]))
date = datetime.fromtimestamp(int(epoch), timezone.utc).strftime("%d %B %Y")
edition = ("Design preview    /    " if model["preview"] else "") + f"Edition {version}"
for suffix, title, subtitle, body in [
        ("", "Go Defensive\nCoding Standard", "Requirements and practice", standard()),
        ("-validation", "Validation and\nexperiment notes", "Go 1.26.12 and Go 1.27.5", validation())]:
    output = Path(f"build/gdcs-{version}{suffix}")
    code = f'#let editionmark = {q(edition)}\n#let rules = json("entries.json")\n'
    code += f'#set document(title: {q("GDCS · " + title.replace(chr(10), " "))}, author: "FredericCJ")\n'
    code += Path("publishing/book.typ").read_text()
    code += f'\n#cover({q(title)}, {q(subtitle)}, editionmark, {q(date)})\n\n' + body
    typ = Path(str(output) + ".typ")
    pdf = Path(str(output) + ".pdf")
    typ.write_text(code)
    subprocess.run(["typst", "compile", "--root", ".", "--ignore-system-fonts", "--font-path",
                    "build/fonts", typ, pdf], env={**os.environ, "SOURCE_DATE_EPOCH": epoch}, check=True)
    reader = PdfReader(pdf)
    content = "\f".join(page.extract_text() for page in reader.pages)
    expected = [d["id"] for d in model["directives"]] if not suffix else ["hypotheses", "Conclusions"]
    if not reader.outline or "MPL-2.0" not in content or any(k not in content for k in expected):
        raise ValueError(f"Incomplete publication {pdf}")
    print(pdf, len(reader.pages), "pages")
