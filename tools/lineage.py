#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B13. Audit the C provision index and the migration from GDCS v2.0.1."""

import argparse
from collections import Counter, defaultdict
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]
EVIDENCE = ROOT / "evidence/lineage"
BASELINE = EVIDENCE / "v2.0.1.json"
FIELDS = ("id", "level", "verification", "requirement", "applicability", "checks", "deviations")
KINDS = ("direct", "adapted", "boundary-specific", "inapplicable", "gap")
# SHA-256 over sorted source IDs joined with LF (without final LF). Inventory
# changes require an edition review, independent of the chosen Go interpretation.
SOURCES = {
    "BARR-C:2018": ("publisher-edition", "b56db34f93e3fc3c84df82f677d1292fd51005ca91493e67cf621075d70dfd24"),
    "CERT-C:2016": ("publisher-edition", "790fde531311a09ef6c864c675b426ebdc6894ac7d4df5b59693627479820999"),
    "MISRA-C:2025": ("primary-crosscheck", "c6071cf1b9805144b7a87cbeb0110d5d5c53015333ea38b5ae263ff5bff09290"),
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"Duplicate JSON key {key}")
        result[key] = value
    return result


def read_json(path):
    return json.loads(path.read_bytes(), object_pairs_hook=unique)


def policy_digest(record):
    fields = {key: record[key] for key in FIELDS}
    return sha(json.dumps(fields, sort_keys=True).encode())


def check_baseline(path):
    """Optional independent reconstruction from the tagged register."""
    if sha(path.read_bytes()) != "fdfb2bfbd8520a75ef322f2a6d462d27bb55d9c082c5eb153ecf3ed70c6434af":
        raise ValueError("Expected unmodified v2.0.1 docs/directives.json")
    records = read_json(path)["directives"]
    rebuilt = {r["id"]: {"level": r["level"], "digest": policy_digest(r)} for r in records}
    if rebuilt != read_json(BASELINE):
        raise ValueError("Reconstructed baseline differs from migration snapshot")


def validate(index, active):
    if index.keys() != {"sources", "provisions"} or index["sources"].keys() != SOURCES.keys():
        raise ValueError("Unexpected lineage editions")
    inventory = defaultdict(set)
    for item in index["provisions"]:
        if item.keys() != {"source", "id", "disposition", "directives", "rationale"}:
            raise ValueError("Unexpected provision fields")
        source, identifier = item["source"], item["id"]
        label = f"{source} {identifier}"
        if source not in SOURCES or identifier in inventory[source]:
            raise ValueError(f"Unknown edition or duplicate identifier {label}")
        inventory[source].add(identifier)
        outcome, targets = item["disposition"], item["directives"]
        if (outcome not in KINDS or not isinstance(targets, list)
                or bool(targets) != (outcome in KINDS[:3])
                or len(set(targets)) != len(targets) or set(targets) - active):
            raise ValueError(f"Invalid disposition or GDCS targets for {label}")
        reason = item["rationale"]
        if not isinstance(reason, str) or len(reason.strip()) < 20 or any(c in reason for c in "|\r\n"):
            raise ValueError(f"Missing or malformed application rationale for {label}")

    for edition, (status, digest) in SOURCES.items():
        source = index["sources"][edition]
        urls = ("url", "corroboration", "second_index", "disapplied") if status == "primary-crosscheck" else ("url",)
        if (sha("\n".join(sorted(inventory[edition])).encode()) != digest
                or source["status"] != status
                or any(not source[key].startswith("https://") for key in urls)
                or not source["title"].strip() or not source["unit"].strip()):
            raise ValueError(f"Unrecognized inventory or source status for {edition}")


def negative_controls(index, active):
    """Mutate copies in memory so each structural claim has a failing case."""
    rows = index["provisions"]
    cases = {
        "missing": rows[1:],
        "duplicate": rows + rows[:1],
        "renumbered": [dict(rows[0], id="1.1.z")] + rows[1:],
        "unknown-target": [dict(rows[0], directives=["ZZZ-99"])] + rows[1:],
        "empty-rationale": [dict(rows[0], rationale=" ")] + rows[1:],
        "false-gap": [dict(rows[0], disposition="gap")] + rows[1:],
        "missing-target": [dict(rows[0], disposition="direct", directives=[])] + rows[1:],
        "unknown-relation": [dict(rows[0], disposition="certified")] + rows[1:],
    }
    for name, provisions in cases.items():
        try:
            validate(dict(index, provisions=provisions), active)
        except ValueError:
            continue
        raise ValueError(f"B13 accepted negative control {name}")
    return list(cases)


def reviewed_content(index, register):
    """Cover every MISRA link and the GDCS meaning it points to, independent of release numbering."""
    rows = [r for r in index["provisions"] if r["source"] == "MISRA-C:2025"]
    targets = {code for r in rows for code in r["directives"]}
    terms = {r["id"]: {k: v for k, v in r.items() if k != "revision"}
             for r in register["directives"] if r["id"] in targets}
    return sha(json.dumps([rows, terms], sort_keys=True, ensure_ascii=False).encode())


def check_review(index, register):
    receipt = read_json(EVIDENCE / "review.json")
    if (receipt.get("reviewed_sha256") != reviewed_content(index, register)
            or receipt.get("inventory") != 223 or receipt.get("active") != 222
            or receipt.get("inactive") != ["R15.5"] or receipt.get("independent") is not False
            or not all(receipt.get(k) for k in ("method", "date", "reviewer", "limits"))
            or index["sources"]["MISRA-C:2025"]["status"] != "primary-crosscheck"):
        raise ValueError("Missing or stale MISRA comparison record")
    return receipt


def audit(index, register):
    if sha(BASELINE.read_bytes()) != "a4d89e7cf33ddfee7740464a2062a1f69679c0529369abcc229d8b1da6a0e74e":
        raise ValueError("Unexpected v2.0.1 baseline snapshot")
    baseline = read_json(BASELINE)
    active = {record["id"] for record in register["directives"]}
    if len(active) != len(register["directives"]) or baseline.keys() - active:
        raise ValueError("Duplicate GDCS identifier or missing v2 directive")
    validate(index, active)
    receipt = check_review(index, register)
    reverse = defaultdict(list)
    totals = {source: Counter(dict.fromkeys(KINDS, 0)) for source in SOURCES}
    for row in index["provisions"]:
        source = row["source"]
        totals[source][row["disposition"]] += 1
        for target in row["directives"]:
            reverse[target].append(f"{source} {row['id']}")

    migration = {}
    actions = Counter()
    for item in register["directives"]:
        key = item["id"]
        previous = baseline.get(key)
        if not previous:
            action = "new"
        elif previous["digest"] == policy_digest(item):
            action = "retained"
        else:
            action = "revised"
        actions[action] += 1
        migration[key] = {
            "action": action, "previous_level": previous and previous["level"],
            "level": item["level"], "profiles": item["profiles"], "provisions": reverse.get(key, []),
        }
    return {
        "battery": "B13", "version": register["version"], "baseline": "2.0.1",
        "comparison_fields": FIELDS, "migration_counts": actions, "migration": migration,
        "counts": totals, "linked_directives": len(reverse),
        "negative_controls_rejected": negative_controls(index, active),
        "comparison": receipt,
        "index_sha256": sha((ROOT / "standard/lineage.json").read_bytes()),
        "scope": "Structural checks plus a separately recorded private source comparison. No certification.",
    }


def markdown(index, result):
    totals = result["counts"]
    actions = result["migration_counts"]
    rows = index["provisions"]
    gaps = [row for row in rows if row["disposition"] == "gap"]
    misra = index["sources"]["MISRA-C:2025"]
    parts = [
        "<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->",
        "<!-- SPDX-" "License-Identifier: MPL-2.0 -->",
        "",
        "# C standards crosswalk and migration from GDCS 2.0.1",
        "",
        f"GDCS {result['version']} · B13 source audit",
        "",
        "Start with a GDCS identifier in the migration table or a C provision in an edition table. "
        "Read each rationale as an engineering comparison. Only GDCS defines the Go obligation. "
        "Neither the number of links nor a passing test establishes compliance with a C standard.",
        "",
        "## What changes in Go",
        "",
        "- **Readability.** BARR-C 1.3.b and 3.5.a lead to different concrete choices in Go. "
        "The opening brace stays on the header line to avoid "
        "[automatic semicolon insertion](https://go.dev/ref/spec#Semicolons). "
        "Editors retain the tabs emitted by gofmt.",
        "- **Correctness.** CERT INT30-C and INT32-C converge on NUM-03. A wrapped length can "
        "invalidate a size check even when the language defines the arithmetic result. "
        "Check the product before adding overhead or converting to int.",
        "- **Resources.** MISRA D4.12 motivates predictable resource use. A Go allocation limit "
        "must account for concurrent requests and retained buffers. Moving bytes outside the Go "
        "heap adds a separate quota and a deterministic release obligation under MEM-11–13.",
        f"- **Control flow.** The [2025 change note]({misra['disapplied']}) identifies R15.5 "
        "as disapplied. Go guard returns remain compatible with explicit cleanup on all paths.",
        "- **Concurrency.** R22.16 illustrates a boundary between models. Go allows "
        "[another goroutine to release a mutex](https://pkg.go.dev/sync#Mutex.Unlock). "
        "Review how the responsibility transfers and what happens if work is cancelled.",
        "",
        "### An unresolved evaluation-order hazard",
        "",
        "Consider a parser that records its current offset while consuming a field. If "
        "`p.take()` updates `p.offset`, this single statement can record either offset.",
        "",
        "```go",
        "start, field := p.offset, p.take()",
        "```",
        "",
        "The [Go evaluation order rules](https://go.dev/ref/spec#Order_of_evaluation) "
        "do not order this ordinary read against the call. Split the operations when "
        "the pre-call value matters.",
        "",
        "```go",
        "start := p.offset",
        "field := p.take()",
        "```",
        "",
        "Both forms can be race-free. A passing test on one compiler cannot settle "
        "this question. CTL-07 requires a review of all permitted orderings.",
        "",
        "## B13 experiment",
        "",
        "**Hypothesis.** Every provision in the selected editions can receive one explicit "
        "disposition, including an open gap. Every GDCS 2.0.1 ID can be traced into this edition.",
        "",
        "**Method.** Identify the hazard, decide which Go mechanism changes it and record the "
        "remaining check or gap. Count lettered BARR-C provisions, published CERT rule IDs and "
        f"identifiers in the [MISRA publisher edition]({misra['url']}). "
        f"Compare public topic indexes from [Perforce]({misra['corroboration']}) and "
        f"[MathWorks]({misra['second_index']}). No licensed wording is included.",
        "",
        "**Private comparison · 16 December 2026.** OpenAI Codex performed the local "
        "comparison authorized by the maintainer. Two PDF readers located the body and "
        "summary identifiers. Normalized topic checks matched 208 entries to both public "
        "indexes, 11 to Perforce alone and four to MathWorks alone. We used the publisher "
        "inventory for active status and reviewed the proposed Go targets, scope and "
        "rationales, including conditional obligations and the inactive entry. "
        "Source categories and exceptions do not transfer automatically. This was an "
        "AI-assisted engineering review. It provides neither independent approval nor a "
        "clause-by-clause equivalence finding.",
        "",
        "**Changes since rc.1.** Review identified six further gaps alongside 18 published "
        "ones. Twenty-two now have Go adaptations and two have boundary-specific mappings. "
        "Advisory targets remain advisory. Separate controls test register integrity, "
        "access to real hosts and actual program behavior.",
        "",
        "**Procedure and expectation.** Run `python3 tools/generate.py --check` and "
        "`python3 tools/lineage.py --check` at the repository root. Expect the sorted ID "
        "fingerprints to match, every target to resolve, every rationale to be present "
        "and every malformed in-memory control to fail. To verify the frozen baseline, run "
        "`git show v2.0.1:docs/directives.json > build/v2.json` after creating build/ and then "
        "`python3 tools/lineage.py --check --baseline-file build/v2.json`.",
        "",
        f"**Result.** Of {len(rows)} provisions, {sum(bool(r['directives']) for r in rows)} "
        f"link to {result['linked_directives']} distinct GDCS IDs. The others record exclusions "
        f"or gaps. The checker rejected {len(result['negative_controls_rejected'])} "
        "mutations covering missing, duplicate and changed IDs, undeclared targets, empty reasons, "
        "inconsistent links and unsupported dispositions.",
        "",
        "Edition | Direct | Adapted | Boundary-specific | Inapplicable | Gap | Total",
        "--- | ---: | ---: | ---: | ---: | ---: | ---:",
    ]
    for source, counts in totals.items():
        parts.append(" | ".join([source, *(str(counts[k]) for k in KINDS), str(sum(counts.values()))]))
    parts += [
        "",
        f"**Conclusion and limits.** The selected inventories reconcile with {len(gaps)} "
        "unmapped gaps. An adaptation can intentionally have a narrower scope. This structural "
        "audit cannot determine semantic equivalence, find errors in the source index, prove "
        "program behavior or replace independent review. It requires no Go runtime.",
        "",
        "## Reading the relationships",
        "",
        "- **Direct** indicates a shared objective with an explicit GDCS obligation.",
        "- **Adapted** changes scope, mechanism or convention to fit Go.",
        "- **Boundary-specific** applies when a native adapter, unsafe operation or foreign ABI is involved.",
        "- **Inapplicable** covers unavailable constructs, language guarantees and intentionally excluded conventions.",
        "- **Gap** records an issue without a sufficiently specific GDCS obligation.",
        "",
    ]
    if gaps:
        parts += ["## Open questions", "", "Edition | Provision | Issue to review", "--- | --- | ---"]
        parts.extend(f"{r['source']} | {r['id']} | {r['rationale']}" for r in gaps)
    parts += [
        "",
        "## Migration by GDCS identifier",
        "",
        f"The audit found {actions['retained']} unchanged obligations, {actions['revised']} "
        f"revised and {actions['new']} new. The comparison covers "
        f"{', '.join(result['comparison_fields'])}. New profile, analysis and risk metadata "
        "require separate review. A dash in the source column means no analogy was selected. "
        "These directives retain their own Go or security rationale.",
        "",
        "For DEP-01 include the pinned gdcscheck in the tool inventory. Re-evaluate applicable "
        "profiles and collect evidence for new obligations before transferring old decisions. "
        "An identifier retained across editions does not renew an approval.",
        "",
        "GDCS | Change | Level | Profiles | C provisions",
        "--- | --- | --- | --- | ---",
    ]
    for key, item in result["migration"].items():
        level = item["level"]
        if item["previous_level"] and item["previous_level"] != level:
            level = f"{item['previous_level']} → {level}"
        refs = ", ".join(item["provisions"]) or "—"
        parts.append(f"{key} | {item['action']} | {level} | {', '.join(item['profiles'])} | {refs}")
    for edition, source in index["sources"].items():
        parts += [
            "", f"## {edition}", "",
            f"[{source['title']}]({source['url']}). {source['unit']}", "",
            "Provision | Disposition | GDCS | Application rationale",
            "--- | --- | --- | ---",
        ]
        for row in rows:
            if row["source"] == edition:
                targets = ", ".join(row["directives"]) or "—"
                parts.append(f"{row['id']} | {row['disposition']} | {targets} | {row['rationale']}")
    return "\n".join(parts) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="fail on stale output without writing")
    parser.add_argument("--baseline-file", type=Path, help="verify the tagged v2.0.1 directive register")
    args = parser.parse_args()
    if args.baseline_file:
        check_baseline(args.baseline_file)
    index = read_json(ROOT / "standard/lineage.json")
    result = audit(index, read_json(ROOT / "docs/directives.json"))
    outputs = {
        EVIDENCE / "audit.json": json.dumps(result, indent=2) + "\n",
        ROOT / "docs/lineage.md": markdown(index, result),
    }
    for path, contents in outputs.items():
        if args.check:
            if path.read_bytes() != contents.encode():
                raise ValueError(f"Stale {path}. Run python3 tools/lineage.py")
        else:
            path.write_bytes(contents.encode())
    print(f"B13 validated {len(index['provisions'])} provisions and {len(result['migration'])} directives.")


if __name__ == "__main__":
    try:
        main()
    except (AttributeError, KeyError, TypeError, ValueError, OSError) as error:
        sys.exit(f"B13 validation failed. {error}")
