#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Summarize reported external control evidence independently of GDCS decisions."""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import sys


REGISTER = Path(__file__).resolve().parents[1] / "standard" / "controls.json"
PROFILES = {"baseline", "memory-sensitive", "external-memory", "service",
            "open-source", "distribution"}
STATUSES = ("verified", "inapplicable", "partial", "failed")
# Fingerprint the versioned ID and level sets, independently of mapping edits.
TARGETS = {
    "ASVS": ("5.0.0", "service", "3e51ab9bcc90476d80a731eb6abbfb47937f7446e0dae0af2763061d99f866a7"),
    "OSPS": ("2026.08.28", "open-source", "5dc4fa0dfab7d4ac6e9d577697f8c331cd908a19f6b4b7c4d520afc273ed0fd5"),
    "SLSA": ("1.2", "distribution", "7c7c0de4febacde49efdff035c5bf0691272e90773ff48c76ea2a3dc8bde7709"),
}


def _unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"Duplicate JSON key {key!r}")
        result[key] = value
    return result


def read_json(path):
    return json.loads(Path(path).read_text(encoding="utf-8"), object_pairs_hook=_unique)


def _text(value):
    return (isinstance(value, str) and bool(value) and value == value.strip()
            and len(value.splitlines()) == 1)


def _labels(labels, pattern):
    return (isinstance(labels, list)
            and all(_text(label) and re.fullmatch(pattern, label) for label in labels)
            and len(labels) == len(set(labels)))


def load_controls(path=REGISTER):
    """Reject incomplete versions, unknown profiles and misleading relationships."""
    doc = read_json(path)
    if not isinstance(doc, dict) or not isinstance(doc.get("controls"), list):
        raise ValueError("Expected a control register")
    sources = doc.get("frameworks")
    if not isinstance(sources, dict) or sources.keys() != TARGETS.keys():
        raise ValueError("Unexpected security framework set")
    risk_sources = doc.get("risks")
    if not isinstance(risk_sources, dict) or any(
            not isinstance(risk_sources.get(key), dict)
            or risk_sources[key].get("version") != version
            for key, version in (("A", "2025"), ("API", "2023"))):
        raise ValueError("Unexpected risk reference edition")
    seen = set()
    identifiers = {key: [] for key in TARGETS}
    for control in doc["controls"]:
        if not isinstance(control, dict) or not all(_text(control.get(k)) for k in (
                "id", "framework", "profile", "owner", "rationale", "evidence_needed",
                "evidence_class", "relation")):
            raise ValueError("Incomplete control metadata")
        key, framework = control["id"], control["framework"]
        if key in seen or framework not in TARGETS:
            raise ValueError(f"Duplicated or unrecognized control {key!r}")
        seen.add(key)
        links = control.get("directives")
        risks = control.get("risks")
        if (type(control.get("level")) is not int
                or control["profile"] != TARGETS[framework][1]
                or not _labels(links, r"[A-Z]{3}-[0-9]{2,}")
                or control["relation"] != ("supports" if links else "external")
                or not risks or not _labels(risks, r"A(?:0[1-9]|10):2025|API(?:[1-9]|10):2023")
                or framework != "ASVS" and not _text(control.get("anchor"))):
            raise ValueError(f"Invalid control mapping for {key!r}")
        identifiers[framework].append(f'{key}={control["level"]}')
    for framework, (version, profile, digest) in TARGETS.items():
        source = sources[framework]
        items = "\n".join(sorted(identifiers[framework])).encode()
        if (not isinstance(source, dict) or source.get("version") != version
                or source.get("profile") != profile or not _text(source.get("source"))
                or hashlib.sha256(items).hexdigest() != digest):
            raise ValueError(f"Unexpected {framework} edition or control population")
    return doc


def build_report(profiles, evidence=None, controls=None, context=None):
    """Return a deterministic gap report. Evidence references are opaque strings."""
    if isinstance(profiles, str):
        profiles = [profiles]
    active = set(profiles) | {"baseline"}
    if active - PROFILES:
        raise ValueError(f"Unknown security report profiles {sorted(active - PROFILES)}")
    register = load_controls(REGISTER if controls is None else controls)
    rows = [item.copy() for item in register["controls"] if item["profile"] in active]
    register_path = REGISTER.parents[1] / "docs" / "directives.json"
    directives = {d["id"]: set(d["profiles"]) for d in read_json(register_path)["directives"]}
    for row in rows:
        links = row["directives"]
        if set(links) - directives.keys():
            raise ValueError("Unknown GDCS support link")
        row["outsideProfiles"] = [code for code in links if not directives[code] & active]
    if evidence is None:
        evidence = {}
    if not isinstance(evidence, dict):
        raise ValueError("Expected an evidence object indexed by control ID")
    unknown = evidence.keys() - {item["id"] for item in rows}
    if unknown:
        raise ValueError(f"Unknown or out-of-scope evidence IDs {sorted(unknown)}")
    counts = Counter(dict.fromkeys((*STATUSES, "missing"), 0))
    for item in rows:
        key = item["id"]
        if key in evidence:
            decision = evidence[key]
            if (not isinstance(decision, dict)
                    or decision.keys() != {"status", "evidence", "rationale"}
                    or decision["status"] not in STATUSES
                    or not all(_text(value) for value in decision.values())):
                raise ValueError(f"Invalid evidence for {key!r}")
            item["status"] = decision["status"]
            item["evidence"] = decision["evidence"]
            item["assessment_rationale"] = decision["rationale"]
        else:
            item["status"] = "missing"
        counts[item["status"]] += 1
    selected = {k: v for k, v in register["frameworks"].items() if v["profile"] in active}
    verified = {r["framework"] for r in rows if r["status"] == "verified"}
    status = "reported"
    if not selected or selected.keys() != verified or counts["missing"] or counts["partial"]:
        status = "incomplete"
    if counts["failed"]:
        status = "findings"
    return {
        "status": status,
        "basis": "reported evidence only",
        "context": context,
        "register": hashlib.sha256(Path(controls or REGISTER).read_bytes()).hexdigest(),
        "profiles": sorted(active),
        "frameworks": selected,
        "risks": register["risks"],
        "counts": dict(counts),
        "controls": rows,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--profile", action="append", choices=sorted(PROFILES), default=[])
    parser.add_argument("--evidence", type=Path, help="JSON decisions keyed by control ID")
    args = parser.parse_args()
    try:
        evidence = {} if args.evidence is None else read_json(args.evidence)
        if not isinstance(evidence, dict):
            raise ValueError("Expected an evidence object")
        report = build_report(args.profile, evidence)
    except (ValueError, OSError) as error:
        parser.error(str(error))
    json.dump(report, sys.stdout, indent=2, ensure_ascii=False)
    print()


if __name__ == "__main__":
    main()
