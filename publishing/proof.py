# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Inspect the actual PDF text, fonts, link targets and full-width highlights."""
from collections import Counter
import hashlib
from pathlib import Path
import re
import shutil
import unicodedata

import pymupdf as fitz

from handbook import handbook

model = handbook()
review = Path("build/review")
gallery = review / "screens"
gallery.mkdir(parents=True, exist_ok=True)
results = []


def require(condition, detail):
    if not condition:
        raise ValueError(detail)


def compact(text):
    return "".join(unicodedata.normalize("NFKC", text).split())


def capture(page, stem, gray=False):
    pix = page.get_pixmap(matrix=fitz.Matrix(1.65, 1.65), colorspace=fitz.csGRAY if gray else fitz.csRGB)
    pix.save(gallery / f"{stem}.png")


def check_document(doc):
    fonts = {}
    for page in doc:
        for ref, _, _, name, *_ in page.get_fonts():
            fonts[ref] = name
        for box in page.get_text("words"):
            require(49 < box[0] and box[2] < 547, (page.number + 1, box))
        for link in page.get_links():
            if link["kind"] != fitz.LINK_URI:
                require(0 <= link["page"] < len(doc), link)
    for ref, name in fonts.items():
        require(("SourceSans3" in name or "SourceCodePro" in name) and doc.extract_font(ref)[-1], name)
    require(len(doc.get_toc()) > 4, doc.name)


def check_entries(doc):
    targets = doc.resolve_names()
    ids = [d["id"] for d in model["directives"]]
    bookmark_ids = [t.split()[0] for _, t, _ in doc.get_toc() if re.match(r"^[A-Z]{3}-\d\d ", t)]
    require(bookmark_ids == ids and set(ids) <= targets.keys(), "Directive bookmarks")
    pages = {key: targets[key]["page"] for key in ids}
    require(len(set(pages.values())) == len(ids), "Unexpected shared entry page")
    for d in model["directives"]:
        key = d["id"]
        page = doc[pages[key]]
        full = page.get_text()
        text = compact(full)
        require(key in full.splitlines()[1], (key, "running head"))
        for field in ("requirement", "gloss", "evidence", "limitations"):
            require(compact(d[field]) in text, (key, field))
        fills = Counter()
        for rect in page.get_drawings():
            if rect["fill"]:
                color = tuple(round(c * 255) for c in rect["fill"])
                fills[color, round(rect["rect"].width)] += 1
        for ex, color in zip(d["examples"], [(255, 227, 230), (212, 243, 231)]):
            expected = compact(ex["caption"] + ex["language"])
            for row in ex["rows"]:
                expected += str(row["n"]) + compact("".join(t for _, t in row["tokens"]))
            require(expected in text and compact(ex["note"]) in text, (key, ex["caption"]))
            marked = sum(r["marked"] for r in ex["rows"])
            require(marked == fills[color, 27] == fills[color, 466], (key, "highlight width"))
    for ch in model["chapters"].values():
        summary = doc[pages[ch["ids"][0]] - 1]
        links = {i.get("nameddest"): i["page"] for i in summary.get_links() if "page" in i}
        require(all(links.get(k) == pages[k] for k in ch["ids"]), ch["title"])
    capture(doc[pages["ERR-06"]], "after-pdf-err-06")
    capture(doc[pages["MEM-10"]], "after-pdf-mem-10-gray", gray=True)
    capture(doc[pages["SEC-01"] - 1], "after-pdf-summary")


for suffix, name in [("", "handbook"), ("-validation", "validation")]:
    pdf = Path("build") / f"gdcs-{model['version']}{suffix}.pdf"
    with fitz.open(pdf) as doc:
        check_document(doc)
        if not suffix:
            check_entries(doc)
        else:
            text = doc[2].get_text()
            require(re.findall(r"^(\d+)\.$", text, re.M)[:6] == list("123456"), "Hypothesis numbering")
        results.append(f"- {name.capitalize()} proof, {len(doc)} pages")
    shutil.copyfile(pdf, review / f"GDCS-{name}-preview.pdf")

old = Path("build/previous.pdf")
if old.exists():
    require(hashlib.sha256(old.read_bytes()).hexdigest() ==
            "3a5802dbab7806307c60f0a6f61b2dd0d2e3080f96f12dfc815b69f9e7da1e17", "v3.0.0 digest")
    with fitz.open(old) as previous:
        capture(previous[23], "before-pdf-err-06")
print("\n".join(results))
(review / "README.md").write_text(
    "<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->\n<!-- SPDX-License-Identifier: MPL-2.0 -->\n\n"
    "# GDCS design preview\n\n" + "\n".join(results) + "\n\n"
    "Read either PDF directly. Compare the images in screens and check coverage.md for the example inventory. "
    "The preview retains the published GDCS 3.0.0 obligations.\n\n"
    "For the website, extract the archive and run "
    "`python3 -m http.server 8000 --bind 127.0.0.1 --directory site`"
    " from this directory. Visit http://127.0.0.1:8000/go-defensive-coding-standard/ and press Ctrl+C to stop. "
    "The Downloads section links to the published release.\n")
