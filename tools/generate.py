#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Validate the standard, reconcile its evidence and generate public formats."""

import argparse
import csv
from datetime import datetime, timezone
import io
import json
from pathlib import Path
import re
import sys

import jsonschema
import yaml

ROOT = Path(__file__).resolve().parents[1]
STANDARD = ROOT / "standard"
DOCS = ROOT / "docs"
CSV_COLUMNS = ("id", "section", "title", "level", "verification",
               "requirement", "evidence", "references")
DECISION_COLUMNS = (
    "decision_id", "rule_id", "classification", "repository", "commit", "path",
    "symbol", "lint_diagnostic", "scope", "rationale", "alternatives", "risk",
    "compensating_controls", "evidence", "owner", "approver", "approval_date",
    "expiry_or_trigger", "status",
)
RUNNER_CHECKS = {
    "versions", "bytes", "gofmt", "metadata", "goimports", "go-mod-tidy",
    "go-mod-verify", "go-build", "go-test", "go-test-race", "govulncheck",
    "test-profile", "gdcscheck",
}


class UniqueLoader(yaml.SafeLoader):
    """Refuse ambiguous YAML before it can overwrite an earlier requirement."""

    def construct_mapping(self, node, deep=False):
        result = super().construct_mapping(node, deep)
        if len(result) != len(node.value):
            raise ValueError(f"Duplicate mapping key near {node.start_mark}")
        return result


def read_yaml(path):
    return yaml.load(path.read_text(encoding="utf-8"), Loader=UniqueLoader)


def markdown(register):
    pins = json.loads((ROOT / "tools/toolchain.json").read_text(encoding="utf-8"))
    older, newer = pins["go"]
    refs = register["references"]
    intro = (STANDARD / "guide.md").read_text(encoding="utf-8").format(
        version=register["version"], older=older, newer=newer,
        lint=pins["golangci-lint"], vuln=pins["govulncheck"], imports=pins["goimports"],
        misra=refs["39"]["url"], cert=refs["49"]["url"], barr=refs["50"]["url"],
    )
    parts = [intro.strip()]
    for key, chapter in register["chapters"].items():
        parts.extend((f"## {key} · {chapter['title']}", chapter["introduction"]))
        for item in register["directives"]:
            if item["id"].partition("-")[0] != key:
                continue
            related = ", ".join(item["tests"])
            parts.extend((
                f"### {item['id']} · {item['title']}",
                f"**{item['level']} · {item['verification']}** — {item['applicability']}",
                item["requirement"],
                f"**Assessment** — {item['kind'].capitalize()} · {item['scope']} · {item['analysis']} · "
                f"{', '.join(item['profiles'])}. Severity {item['risk']['severity']}, "
                f"likelihood {item['risk']['likelihood']}, repair cost {item['risk']['remediation']}.",
                f"**Rationale** — {item['rationale']}",
                f"**Example** — {item['compliant']}\n\n**Pitfall** — {item['noncompliant']}",
                f"**Evidence** — {item['evidence']} · {related}",
                f"**Limits** — {item['limitations']}",
            ))
        parts.append(chapter["example"])
        ids = {ref for item in register["directives"] if item["id"].startswith(key + "-")
               for ref in item["references"]}
        parts.append("Sources · " + " · ".join(
            f"[{num} {refs[num]['title']}]({refs[num]['url']})" for num in sorted(ids)
        ))
    parts.extend((
        "## Experiment index",
        "The B numbers identify related study areas. Consult the experiment report "
        "for the observations, scope and untested cases. A link alone makes no claim "
        "that a directive was exercised or satisfied.",
        "\n".join(f"- {key} · {title}" for key, title in register["batteries"].items()),
        "## References",
        "\n".join(f"- [{num} · {ref['title']}]({ref['url']})" for num, ref in refs.items()),
    ))
    return "\n\n".join(parts) + "\n"


def csv_register(register):
    output = io.StringIO(newline="")
    writer = csv.DictWriter(output, CSV_COLUMNS, extrasaction="ignore", lineterminator="\n")
    writer.writeheader()
    for item in register["directives"]:
        writer.writerow({**item, "references": " ".join(item["references"])})
    return output.getvalue()


def as_json(data):
    return json.dumps(data, ensure_ascii=False, indent=2, allow_nan=False) + "\n"


def version_tuple(value):
    base, _, rc = value.partition("-rc.")
    return (*map(int, base.split(".")), not rc, int(rc or 0))


def validate_register(register, schema, linters):
    jsonschema.Draft202012Validator.check_schema(schema)
    jsonschema.Draft202012Validator(schema).validate(register)
    items = register["directives"]
    by_id = {item["id"]: item for item in items}
    if len(by_id) != len(items):
        raise ValueError("Duplicate directive ID")
    used_checks = set()
    used_references = set()
    used_batteries = set()
    used_chapters = set()
    for key, item in by_id.items():
        chapter = key.partition("-")[0]
        if register["chapters"].get(chapter, {}).get("title") != item["section"]:
            raise ValueError(f"{key} has no matching chapter")
        if set(item["replacements"]) & by_id.keys():
            raise ValueError(f"{key} replaces an active directive")
        if version_tuple(item["revision"]) > version_tuple(register["version"]):
            raise ValueError(f"{key} has a revision newer than the release")
        if item["compliant"].strip() == item["noncompliant"].strip():
            raise ValueError(f"{key} has indistinguishable examples")
        used_checks.update(item["checks"])
        used_references.update(item["references"])
        used_batteries.update(item["tests"])
        used_chapters.add(chapter)
    for field, used, declared in (
        ("references", used_references, register["references"].keys()),
        ("chapters", used_chapters, register["chapters"].keys()),
        ("batteries", used_batteries, register["batteries"].keys()),
        ("checks", used_checks, RUNNER_CHECKS | set(linters)),
    ):
        difference = used.symmetric_difference(declared)
        if difference:
            raise ValueError(f"Unknown or unused {field} in register: {sorted(difference)}")
    return by_id


def calendar_date(value):
    if not re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", value):
        raise ValueError(f"Expected a YYYY-MM-DD date, found {value!r}")
    return datetime.strptime(value, "%Y-%m-%d").date()


def validate_decisions(stream, by_id, today):
    """Check the register's structure, eligibility and dates. Review scope separately."""
    records = csv.DictReader(stream, strict=True)
    if tuple(records.fieldnames or ()) != DECISION_COLUMNS:
        raise ValueError("Unexpected deviation register header")
    seen = set()
    for row in records:
        if None in row or not all(value and value.strip() for value in row.values()):
            raise ValueError(f"Incomplete deviation register row {records.line_num}")
        decision = row["decision_id"]
        if decision in seen or not re.fullmatch(r"DEV-[0-9]+", decision):
            raise ValueError(f"Invalid or duplicate decision ID {decision}")
        seen.add(decision)
        if not re.fullmatch(r"(?:[0-9a-f]{40}|[0-9a-f]{64})", row["commit"]):
            raise ValueError(f"{decision} must identify the reviewed commit")
        rule = by_id.get(row["rule_id"])
        if not rule or row["classification"] not in {"deviation", "false-positive"}:
            raise ValueError(f"{decision} has an unknown rule or classification")
        if row["classification"] == "deviation" and rule["level"] != "Required":
            raise ValueError(f"{decision} can only deviate from Required directives")
        if row["owner"].strip().casefold() == row["approver"].strip().casefold():
            raise ValueError(f"{decision} needs an independent approver")
        approved = calendar_date(row["approval_date"])
        if approved > today:
            raise ValueError(f"{decision} has a future approval")
        if row["status"] not in {"active", "closed"}:
            raise ValueError(f"{decision} has an unknown status")
        expiry = row["expiry_or_trigger"]
        if expiry.startswith("trigger:") and expiry.removeprefix("trigger:").strip():
            if row["status"] == "active":
                print(f"{decision} needs review of {expiry}", file=sys.stderr)
            continue
        until = calendar_date(expiry)
        if until <= approved or (row["status"] == "active" and until <= today):
            raise ValueError(f"{decision} has an invalid or expired approval")
    return len(seen)


def enforcement(register):
    table = io.StringIO(newline="")
    writer = csv.writer(table, lineterminator="\n")
    writer.writerow(("id", "profiles", "level", "kind", "scope", "analysis", "verification",
                     "checks", "tests", "deviations", "severity", "likelihood", "remediation"))
    for directive in register["directives"]:
        writer.writerow([directive["id"], " ".join(directive["profiles"]), directive["level"],
                         directive["kind"], directive["scope"], directive["analysis"],
                         directive["verification"], " ".join(directive["checks"]),
                         " ".join(directive["tests"]), directive["deviations"],
                         *(directive["risk"][k] for k in ("severity", "likelihood", "remediation"))])
    return table.getvalue()


def outputs(register, schema):
    return {
        "standard.md": markdown(register),
        "rules.csv": csv_register(register),
        "enforcement.csv": enforcement(register),
        "directives.json": as_json(register),
        "schema.json": as_json(schema),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="reject stale outputs without writing")
    parser.add_argument("--deviations", type=Path, default=DOCS / "deviations.csv",
                        help="use this CSV register in place of the repository register")
    args = parser.parse_args()
    register = read_yaml(STANDARD / "directives.yaml")
    schema = read_yaml(STANDARD / "schema.yaml")
    linters = read_yaml(ROOT / ".golangci.yml")["linters"]["enable"]
    by_id = validate_register(register, schema, linters)
    with args.deviations.open(encoding="utf-8", newline="") as stream:
        decisions = validate_decisions(stream, by_id, datetime.now(timezone.utc).date())
    for filename, content in outputs(register, schema).items():
        path = DOCS / filename
        data = content.encode("utf-8")
        if args.check:
            if not path.exists() or path.read_bytes() != data:
                raise ValueError(f"Stale {path}. Run python3 tools/generate.py")
        else:
            path.write_bytes(data)
    print(f"Validated {len(by_id)} directives, {len(linters)} linters and {decisions} decisions.")


if __name__ == "__main__":
    try:
        main()
    except (csv.Error, KeyError, OSError, TypeError, ValueError, yaml.YAMLError,
            jsonschema.ValidationError, jsonschema.SchemaError) as exc:
        sys.exit(f"Standard validation failed. {exc}")
