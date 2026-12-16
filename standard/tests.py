#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B01. Exercise the public register, export formats and deviation decisions."""

from copy import deepcopy
import csv
from datetime import date
import io
import json
from pathlib import Path
import re
import sys
import unittest

import jsonschema
import yaml

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import diagnostics
import generate


class Register(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.source = generate.read_yaml(generate.STANDARD / "directives.yaml")
        cls.schema = generate.read_yaml(generate.STANDARD / "schema.yaml")
        cls.linters = generate.read_yaml(generate.ROOT / ".golangci.yml")["linters"]["enable"]
        cls.by_id = generate.validate_register(cls.source, cls.schema, cls.linters)

    def test_original_ids_reserved(self):
        prefixes = "SRC FMT IMP NAM DOC API CTL ERR NUM DAT RES CON CTX INP SEC NET SYS DEP TST GOV"
        original = {f"{p}-{n:02}" for p in prefixes.split() for n in range(1, 7)}
        retired = {old for item in self.by_id.values() for old in item["replacements"]}
        self.assertLessEqual(original, self.by_id.keys() | retired)

    def test_export_consistency(self):
        rendered = generate.outputs(self.source, self.schema)
        self.assertEqual(json.loads(rendered["directives.json"]), self.source)
        self.assertEqual(json.loads(rendered["schema.json"]), self.schema)
        headings = re.findall(r"^### ([A-Z]{3}-[0-9]+) · ", rendered["standard.md"], re.M)
        self.assertCountEqual(headings, list(self.by_id))
        rows = list(csv.DictReader(io.StringIO(rendered["rules.csv"])))
        self.assertEqual([row["id"] for row in rows], list(self.by_id))
        for row in rows:
            item = self.by_id[row["id"]]
            row["references"] = row["references"].split()
            self.assertEqual(row, {field: item[field] for field in generate.CSV_COLUMNS})

    def test_duplicate_yaml_key(self):
        with self.assertRaisesRegex(ValueError, "Duplicate mapping key"):
            yaml.load("level: Required\nlevel: Advisory\n", Loader=generate.UniqueLoader)

    def test_inconsistent_registers(self):
        changes = (
            {"id": "SRC-02"},
            {"section": "Incorrect"},
            {"revision": "9999.0.0"},
            {"replacements": ["SRC-01"]},
            {"references": ["999"]},
            {"tests": ["B999"]},
            {"checks": ["missing-linter"]},
            {"checks": []},
            {"deviations": "approval-required"},
            {"level": "Optional"},
            {"rationale": " "},
            {"unrecognized": True},
        )
        for change in changes:
            with self.subTest(change=change):
                data = deepcopy(self.source)
                data["directives"][0].update(change)
                with self.assertRaises((ValueError, jsonschema.ValidationError)):
                    generate.validate_register(data, self.schema, self.linters)

    def test_diagnostic_references(self):
        for name, key in diagnostics.DEFAULTS.items():
            self.assertIn(name, self.by_id[key]["checks"])
        for name, codes in diagnostics.CODES.items():
            for key in codes.values():
                self.assertIn(name, self.by_id[key]["checks"])

    def decisions(self, *changes):
        item = dict.fromkeys(generate.DECISION_COLUMNS, "fixture")
        item.update(decision_id="DEV-001", rule_id="SYS-01", classification="deviation",
                    commit="1" * 40, owner="writer", approver="reviewer", status="active",
                    approval_date="2026-01-01", expiry_or_trigger="2026-12-01")
        buf = io.StringIO(newline="")
        writer = csv.DictWriter(buf, generate.DECISION_COLUMNS)
        writer.writeheader()
        for change in changes:
            writer.writerow({**item, **change})
        buf.seek(0)
        return generate.validate_decisions(buf, self.by_id, date(2026, 6, 1))

    def test_reviewable_decisions(self):
        self.assertEqual(self.decisions(), 0)
        self.assertEqual(self.decisions(
            {},
            {"decision_id": "DEV-002", "rule_id": "SRC-01", "classification": "false-positive"},
            {"decision_id": "DEV-003", "status": "closed", "expiry_or_trigger": "2026-03-01"},
            {"decision_id": "DEV-004", "expiry_or_trigger": "trigger:adapter replacement"},
        ), 4)

    def test_invalid_decisions(self):
        for change in (
            {"approver": " Writer "},
            {"compensating_controls": ""},
            {"scope": "  "},
            {"commit": "main"},
            {"decision_id": "123"},
            {"rule_id": "XXX-01"},
            {"rule_id": "GOV-02"},
            {"rule_id": "GOV-01"},
            {"rule_id": "GOV-06"},
            {"approval_date": "2026-12-01"},
            {"approval_date": "2026-02-29"},
            {"expiry_or_trigger": "2026-06-01"},
            {"expiry_or_trigger": "2026-05-31"},
            {"expiry_or_trigger": "trigger: "},
            {"expiry_or_trigger": "never"},
            {"classification": "exemption"},
            {"status": "accepted"},
        ):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.decisions(change)
        with self.assertRaisesRegex(ValueError, "duplicate"):
            self.decisions({}, {})


if __name__ == "__main__":
    unittest.main(verbosity=2)
