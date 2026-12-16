# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""One editorial model and line tokenizer for the website and the books."""
import json
from pathlib import Path
import re
from collections import Counter

import jsonschema
from markdown_it import MarkdownIt
from pygments.lexer import RegexLexer
from pygments.lexers import get_lexer_by_name
from pygments.token import Token as T
import yaml

REPO = "https://github.com/FredericCJ/go-defensive-coding-standard"
BASE = "/go-defensive-coding-standard/"
MARKDOWN = MarkdownIt().enable("table")
LANGUAGES = {"go": "Go", "sh": "Shell", "ini": "INI", "text": "Record", "diff": "Diff",
             "json": "JSON", "yaml": "YAML", "toml": "TOML", "gomod": "go.mod"}
VARIANTS = ("bad", "good")


def unique(items):
    data = {}
    for key, value in items:
        if key in data:
            raise ValueError(f"Duplicate key {key}")
        data[key] = value
    return data


def read(path):
    return json.loads(Path(path).read_text(), object_pairs_hook=unique)


def selected(spec, size):
    indices = set()
    if not spec:
        return indices
    for item in spec.split(","):
        if not re.fullmatch(r"[1-9]\d*(?:-[1-9]\d*)?", item):
            raise ValueError(f"Invalid highlight {item!r}")
        bounds = item.split("-")
        first, last = int(bounds[0]), int(bounds[-1])
        if not first <= last <= size or indices.intersection(range(first, last + 1)):
            raise ValueError(f"Overlapping or out-of-bounds highlight {item!r}")
        indices.update(range(first, last + 1))
    return indices


def category(kind):
    for family, style in ((T.Comment, "comment"), (T.Literal.String, "string"),
                          (T.Literal.Number, "numeric"), (T.Keyword, "keyword"),
                          (T.Name.Builtin, "builtin"), (T.Name.Function, "function"),
                          (T.Name.Class, "builtin"), (T.Name.Tag, "function"),
                          (T.Name.Attribute, "function"), (T.Operator, "operator"),
                          (T.Generic.Inserted, "string"), (T.Generic.Deleted, "numeric")):
        if kind in family:
            return style
    return "plain"


class RecordLexer(RegexLexer):
    """Mark record fields, byte offsets and explicit state transitions."""
    tokens = {"root": [
        (r"^[^\n]+?(?=  +|: )", T.Name.Attribute),
        (r"\b[0-9a-f]{2}\b", T.Literal.Number),
        (r"->", T.Operator), (r"\s|.", T.Text),
    ]}


class ModuleLexer(RegexLexer):
    tokens = {"root": [
        (r"//.*", T.Comment),
        (r"\b(module|go|toolchain|require|replace|exclude|retract|tool|godebug)\b", T.Keyword),
        (r"v?\d+\.\d+(?:\.\d+)?", T.Literal.Number),
        (r"=>", T.Operator), (r"\s|.", T.Text),
    ]}


def listing(code, language, caption, focus="", tone="neutral", note=""):
    """Tokenize before splitting multiline strings/comments. Never trim source spaces."""
    if language not in LANGUAGES or "\r" in code or not code.strip():
        raise ValueError((language, caption))
    selected_lines = selected(focus, code.count("\n") + 1)
    lines = [[]]
    custom = {"gomod": ModuleLexer, "text": RecordLexer}
    lexer = custom[language]() if language in custom else get_lexer_by_name(language)
    for _, token, value in lexer.get_tokens_unprocessed(code):
        for i, part in enumerate(value.split("\n")):
            if i:
                lines.append([])
            if part:
                lines[-1].append((category(token), part))
    if "\n".join("".join(t for _, t in row) for row in lines) != code:
        raise ValueError(f"Lexer changed source in {caption}")
    return dict(language=LANGUAGES[language], caption=caption, tone=tone, note=note,
                rows=[dict(n=i, marked=i in selected_lines, tokens=row)
                      for i, row in enumerate(lines, 1)])


def fence(token, caption):
    language, *spec = token.info.split()
    if len(spec) > 1 or (spec and not spec[0].startswith("focus=")):
        raise ValueError(token.info)
    return listing(token.content.removesuffix("\n"), language, caption,
                   spec[0][6:] if spec else "")


def guide():
    preface = Path("docs/standard.md").read_text().split("\n## SRC ·", 1)[0]
    return preface[preface.index("## How to use"):].replace("This release candidate", "This edition")


def handbook():
    register = read("docs/directives.json")
    folder = Path("standard/illustrations")
    schema = jsonschema.Draft202012Validator(yaml.safe_load(Path("publishing/illustration.yaml").read_text()))
    rules = register["directives"]
    index = {d["id"]: d for d in rules}
    chapters = register["chapters"]
    origins = read("evidence/lineage/audit.json")["migration"]
    controls = read("standard/controls.json")["controls"]
    if {f.stem for f in folder.glob("*.json")} != chapters.keys():
        raise ValueError("Illustration chapters do not match the register")
    counts = Counter()
    for name, chapter in chapters.items():
        cases = read(folder / (name + ".json"))
        chapter["ids"] = [k for k in index if k.startswith(name + "-")]
        if set(cases) != set(chapter["ids"]):
            raise ValueError(f"{name} coverage differs from the register")
        for key, case in cases.items():
            schema.validate(case)
            d = index[key]
            counts[case["language"]] += 1
            labels = (("Discouraged", "Preferred") if d["level"] == "Advisory" else
                      ("Noncompliant", "Compliant"))
            d.update(gloss=case["gloss"], examples=[], related=case.get("related", []),
                     controls=[c["id"] for c in controls if key in c["directives"]],
                     ancestry=origins[key]["provisions"])
            if key in d["related"] or set(d["related"]) - index.keys():
                raise ValueError(f"Invalid related directive for {key}")
            if case["bad"]["code"].strip() == case["good"]["code"].strip() or "reject" in case["good"]:
                raise ValueError(f"Invalid contrast in {key}")
            for side, label in zip(VARIANTS, labels):
                example = case[side]
                d["examples"].append(listing(example["code"], case["language"], label,
                                             example["focus"], side, example["note"]))
    for i, d in enumerate(rules):
        d["previous"] = rules[i - 1]["id"] if i else ""
        d["next"] = rules[i + 1]["id"] if i + 1 < len(rules) else ""
        d["extra_checks"] = [name for name in d["checks"] if name.lower() not in d["evidence"].lower()]
        d["deviation"] = {"Mandatory": "Prohibited", "Required": "Approval under GOV-02",
                          "Advisory": "No waiver needed"}[d["level"]]
    # The prerelease layout occupies its own route while v3.0.0 remains immutable.
    register["preview"] = register["version"] == "3.0.0"
    register["path"] = "preview" if register["preview"] else "v" + register["version"]
    register["counts"] = dict(sorted(counts.items()))
    return register
