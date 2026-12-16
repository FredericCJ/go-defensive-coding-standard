# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Typeset the canonical Markdown and the validation report with Typst."""
import json
import os
from pathlib import Path
import re
import subprocess

from markdown_it import MarkdownIt
from pypdf import PdfReader

version = json.loads(Path("docs/directives.json").read_text())["version"]
q = lambda s: json.dumps(s, ensure_ascii=False)
parser = MarkdownIt().enable("table")
epoch = subprocess.check_output(["git", "log", "-1", "--format=%ct"], text=True).strip()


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
                url = f"https://github.com/FredericCJ/go-defensive-coding-standard/blob/v{version}/" + url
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


def convert(source):
    output, table = [], []
    tag, cols, listing, number = "", 0, False, None
    for t in parser.parse(source):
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
                output.append(f"#heading(level: {int(tag[1])-1})[{body}]")
            elif listing:
                output.append(f"#item({q(str(number) + chr(46) if number else chr(8226))})[" + body + "]")
            else:
                output.append(body)
        elif t.type == "fence":
            output.append("#sample(" + q(t.content.rstrip().expandtabs(8)) + ")")
    body = "\n\n".join(output)
    return re.sub(r'(?ms)^#heading\(level: 2\)\[#text\("[A-Z]{3}-\d+.*?^#strong\[#text\("Limits"\)\][^\n]*',
                  lambda m: "#block(breakable: false)[\n" + m[0] + "]\n\n", body)


for suffix, file, title, subtitle in [
        ("", "standard", "Go Defensive\nCoding Standard", "Requirements and practice"),
        ("-validation", "validation", "Validation and\nexperiment notes", "Go 1.26.12 and Go 1.27.5")]:
    output = Path(f"build/gdcs-{version}{suffix}")
    source = Path(f"docs/{file}.md").read_text()
    if file == "validation":
        for study, heading in (("security", "Service and supply-chain experiments"),
                               ("memory", "Allocation, retention and garbage collection"),
                               ("continuous", "Uninterrupted workload measurements")):
            source += f"\n\n## {heading}\n\n" + Path(f"docs/{study}.md").read_text()
    code = Path("publishing/book.typ").read_text()
    code += f'\n#cover({q(title)}, {q(subtitle)}, {q(version)})\n\n' + convert(source)
    typ = Path(str(output) + ".typ")
    pdf = Path(str(output) + ".pdf")
    typ.write_text(code)
    subprocess.run(["typst", "compile", "--root", ".", "--ignore-system-fonts", typ, pdf],
                   env={**os.environ, "SOURCE_DATE_EPOCH": epoch}, check=True)
    reader = PdfReader(pdf)
    content = "\f".join(page.extract_text() for page in reader.pages)
    if not reader.outline:
        raise ValueError("Missing PDF bookmarks")
    expected = re.findall(r"^### ([A-Z]{3}-\d+)", source, re.M) or ["Hypotheses", "Conclusions"]
    missing = [e for e in expected if e not in content]
    if missing or "MPL-2.0" not in content:
        raise ValueError(("Missing from print edition", missing))
    print(pdf, len(reader.pages), "pages")
