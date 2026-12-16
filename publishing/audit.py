# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Check the rendered edition against the register and the original source excerpts."""
from collections import Counter
import configparser
import json
from pathlib import Path
import subprocess
import tomllib

from bs4 import BeautifulSoup
import yaml

from handbook import MARKDOWN, VARIANTS, fence, handbook, listing, read, selected, unique


def require(valid, message):
    if not valid:
        raise ValueError(message)


def check_highlights():
    sample = "func f() {\n\t/* x  \n\n\t */\n}"
    rows = listing(sample, "go", "Whitespace", "1,3-4")["rows"]
    require([r["n"] for r in rows if r["marked"]] == [1, 3, 4], "Highlight selection")
    require(rows[2]["tokens"] == [] and rows[3]["tokens"][0][0] == "comment", "Multiline token")
    for spec in ("0", "-1", "2,", "3-1", "1,1", "2-4,4", "1-6", "1.5", "2, 3"):
        try:
            selected(spec, len(rows))
        except ValueError:
            continue
        raise ValueError(f"Accepted invalid highlight {spec!r}")


def check_record(language, code):
    if language == "yaml":
        require(isinstance(yaml.safe_load(code), dict), "Expected YAML record")
    elif language == "json":
        json.loads(code, object_pairs_hook=unique)
    elif language == "toml":
        tomllib.loads(code)
    elif language == "ini":
        configparser.ConfigParser(interpolation=None).read_string(code)
    elif language == "sh":
        subprocess.run(["sh", "-n"], input=code, text=True, check=True)


def check_boxes(page, examples, name):
    boxes = page.select("figure.listing")
    require(len(boxes) == len(page.select("pre")) == len(examples), f"{name} listing inventory")
    for box, example in zip(boxes, examples):
        label = f"{name} / {example['caption']}"
        require(example["tone"] in box["class"] and box.figcaption.strong.text.strip()
                and box.figcaption.span.text == example["language"], f"{label} caption")
        if example["note"]:
            require(box.figcaption.strong.text == example["caption"] and box.p.text == example["note"],
                    f"{label} explanation")
        lines = box.select("pre > code > .line")
        require(len(lines) == len(example["rows"]), f"{label} line count")
        for n, (line, row) in enumerate(zip(lines, example["rows"]), 1):
            gutter = line.select_one(".number[aria-hidden=true]")
            tokens = [(t["class"][0], t.text) for t in line.select(".source > span")]
            require(gutter and gutter.text == str(n) and ("marked" in line["class"]) == row["marked"]
                    and tokens == row["tokens"] and line.select_one(".source").text == "".join(t for _, t in tokens),
                    f"{label} changed line {n}")


def check_summary(table, items, catalogue=False):
    require([h.text for h in table.select("thead th[scope=col]")] ==
            ["ID", "Directive", "Level", "Verification"], "Summary headings")
    for row, d in zip(table.select("tbody tr"), items, strict=True):
        key = d["id"]
        link = row.select_one("th[scope=row] a")
        title, level, method = row.select("td")
        require(link.text == key and link["href"] == f"../{key.lower()}/"
                and (title.a if catalogue else title).text == d["title"]
                and level.text == d["level"] and method.text == d["verification"], f"{key} summary")
        if catalogue:
            require(title.small.text == d["applicability"] and row["data-id"] == key
                    and row["data-profile"].split() == d["profiles"] and row["data-level"] == level.text
                    and row["data-method"] == method.text, f"{key} filter data")


def check_entry(page, d):
    key = d["id"]
    require(page.h1.text == key + " " + d["title"], f"{key} title")
    sections = ["requirement", "explanation", "examples", "verification", "references"]
    require([h["id"] for h in page.select("article h2")] == sections, f"{key} reading order")
    require(page.select_one(".requirement p").text == d["requirement"], f"{key} normative wording")
    require(d["gloss"] in [p.text for p in page.select("article p")], f"{key} explanation")
    facts = [f"{d['level']} · {d['kind']}", d["verification"] + ("" if d["verification"].lower() == d["analysis"] else " · " + d["analysis"]),
             f"{d['scope']} · {', '.join(d['profiles'])}", d["deviation"], d["applicability"]]
    require([td.text for td in page.select(".facts td")] == facts, f"{key} classification")
    require([td.text for td in page.select(".risk td")] ==
            [d["risk"][k] for k in ("severity", "likelihood", "remediation")], f"{key} risk")
    check_boxes(page, d["examples"], key)


def load(path):
    page = BeautifulSoup((path / "index.html").read_text(), "html.parser")
    require(len(page.select("h1")) == 1, f"{path} main heading")
    level = 0
    for heading in page.select("main :is(h1,h2,h3,h4,h5,h6)"):
        current = int(heading.name[-1])
        require(current <= level + 1 and heading.text.strip(), f"{path} heading {heading.text}")
        level = current
    return page


def audit():
    check_highlights()
    model = handbook()
    edition = Path("public") / model["path"]
    rules = {d["id"]: d for d in model["directives"]}
    require(len(rules) == len(model["directives"]), "Duplicate directive")
    standard = load(edition / "standard")
    catalogue = load(edition / "directives")
    check_summary(catalogue.select_one("table.catalogue"), rules.values(), True)
    check_boxes(catalogue, [], "catalogue")
    if "-rc." not in model["version"]:
        check_boxes(load(Path("public")), [rules["CON-06"]["examples"][1]], "home")

    rows, marked = [], 0
    for table, (key, ch) in zip(standard.select("table.summary"), model["chapters"].items(), strict=True):
        require(table.caption.text == f"{key} · {ch['title']}", f"{key} chapter caption")
        check_summary(table, [rules[k] for k in ch["ids"]])
        cases = read(f"standard/illustrations/{key}.json")
        counts = Counter(c["language"] for c in cases.values())
        for identifier, case in cases.items():
            item = rules[identifier]
            for side, example in zip(VARIANTS, item["examples"], strict=True):
                code = case[side]["code"]
                lines = example["rows"]
                require("\n".join("".join(v for _, v in r["tokens"]) for r in lines) == code,
                        f"{identifier} {side} changed source")
                focus = {r["n"] for r in lines if r["marked"]}
                require(focus and focus == selected(case[side]["focus"], len(lines)),
                        f"{identifier} {side} focus")
                marked += len(focus)
                check_record(case["language"], code)
            check_entry(load(edition / identifier.lower()), item)
        rows.append(f"| {key} · {ch['title']} | {len(cases)} | {counts['go']} | {len(cases)-counts['go']} |")

    pages = {"adoption": "README.md", "changes": "CHANGELOG.md", "experiments": "docs/validation.md"}
    for name in ("standard", "lineage", "security", "memory", "continuous", "conformity"):
        pages[name] = f"docs/{name}.md"
    total = 0
    for name, path in pages.items():
        examples = []
        for token in MARKDOWN.parse(Path(path).read_text()):
            if token.type == "fence":
                check_record(token.info.split()[0], token.content)
                examples.append(fence(token, name))
        check_boxes(standard if name == "standard" else load(edition / name), examples, name)
        total += len(examples)
    check_boxes(load(edition / "downloads"), [], "downloads")

    go = model["counts"]["go"]
    summary = (f"Checked {len(rules)} directives in {len(rows)} chapters, {2 * len(rules)} worked examples "
               f"with {marked} highlighted lines and {total} additional Markdown excerpts.")
    report = [
        "<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->", "<!-- SPDX-License-Identifier: MPL-2.0 -->", "",
        f"# GDCS {model['version']} editorial coverage", "",
        summary, "",
        "Each entry matches the registered requirement, classification and risk ratings. "
        "Chapter summaries and the searchable catalogue include every directive. "
        "Code checks compare syntax tokens, numbering and line emphasis in the generated HTML. "
        "The counts below describe pairs. Each pair contains two examples.", "",
        "| Chapter | Directives | Go pairs | Other pairs |", "|---|---:|---:|---:|", *rows,
        f"| **Total** | {len(rules)} | {go} | {len(rules) - go} |", "",
        "## Limits", "",
        "The audit checks the structure of YAML, TOML, INI and JSON records and the syntax of shell "
        "examples. The Docker jobs check Go compilation, module syntax and selected outcomes separately. "
        "Review records illustrate decisions. Their presence cannot establish operational compliance.", ""
    ]
    output = Path("build/review/coverage.md")
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text("\n".join(report))
    print(summary, output)


if __name__ == "__main__":
    audit()
