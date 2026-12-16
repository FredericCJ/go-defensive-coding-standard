#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B14–B16. Check the mapping contract, service decisions and release bindings."""

from collections import Counter
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
FIXTURE = HERE / "testdata"
sys.path.insert(0, str(ROOT / "tools"))
import security


ALL = ["service", "open-source", "distribution"]
COUNTS = {"ASVS": 253, "OSPS": 24, "SLSA": 7}


def decision(status):
    return {"status": status, "evidence": "mock/record", "rationale": "Synthetic review case."}


class Mapping(unittest.TestCase):
    def test_coverage(self):
        register = security.load_controls()
        rows = register["controls"]
        directives = {d["id"]: d for d in security.read_json(ROOT / "docs/directives.json")["directives"]}
        self.assertEqual(Counter(r["framework"] for r in rows), COUNTS)
        self.assertEqual(Counter(r["level"] for r in rows if r["framework"] == "ASVS"), {1: 70, 2: 183})
        self.assertEqual(sum(not r["directives"] for r in rows), 0)
        for row in rows:
            for code in row["directives"]:
                if row["id"] == "v5.0.0-1.4.3" and code == "MEM-12":
                    self.assertEqual(directives[code]["profiles"], ["external-memory"])
                    continue
                self.assertTrue({"baseline", row["profile"]} & set(directives[code]["profiles"]), row)
        risks = {risk for row in rows for risk in row["risks"]}
        self.assertEqual(risks, {f"A{i:02d}:2025" for i in range(1, 11)} |
                         {f"API{i}:2023" for i in range(1, 11)})

    def test_profile_selection(self):
        for framework, (_, profile, _) in security.TARGETS.items():
            report = security.build_report([profile])
            self.assertEqual(list(report["frameworks"]), [framework])
            self.assertEqual(report["status"], "incomplete")
            self.assertEqual(report["counts"]["missing"], COUNTS[framework])
        for profiles, excluded in ((["service"], ["MEM-12"]), (["service", "external-memory"], [])):
            rows = security.build_report(profiles)["controls"]
            self.assertEqual(next(r for r in rows if r["id"] == "v5.0.0-1.4.3")["outsideProfiles"], excluded)
        empty = security.build_report(["baseline", "memory-sensitive", "external-memory"])
        self.assertEqual(empty["controls"], [])
        self.assertEqual(empty["status"], "incomplete")

    def test_missing_and_decisions(self):
        rows = security.build_report(ALL)["controls"]
        evidence = {r["id"]: decision("verified") for r in rows}
        self.assertEqual(security.build_report(ALL, evidence)["status"], "reported")
        evidence[rows[0]["id"]] = decision("inapplicable")
        evidence[rows[1]["id"]] = decision("partial")
        self.assertEqual(security.build_report(ALL, evidence)["status"], "incomplete")
        evidence[rows[2]["id"]] = decision("failed")
        del evidence[rows[3]["id"]]
        report = security.build_report(ALL, evidence)
        self.assertEqual(report["status"], "findings")
        self.assertEqual(report["counts"], dict(verified=280, inapplicable=1,
                                                partial=1, failed=1, missing=1))
        self.assertEqual(report["controls"][0]["rationale"], rows[0]["rationale"])
        self.assertEqual(report["controls"][0]["assessment_rationale"], "Synthetic review case.")
        self.assertEqual(security.build_report(ALL)["counts"]["missing"], 284)
        excluded = {r["id"]: decision("inapplicable" if r["framework"] == "OSPS" else "verified")
                    for r in rows}
        self.assertEqual(security.build_report(ALL, excluded)["status"], "incomplete")

    def test_unknown_or_unsubstantiated_evidence(self):
        key = "v5.0.0-8.4.1"
        for bad in ([], {"no-key": decision("verified")}, {key: decision("unknown")},
                    {key: dict(decision("verified"), evidence="")},
                    {key: dict(decision("verified"), evidence=" two words ")},
                    {key: dict(decision("inapplicable"), rationale=" ")},
                    {key: dict(decision("verified"), unexpected=True)}):
            with self.assertRaises(ValueError):
                security.build_report(ALL, bad)
        with self.assertRaises(ValueError):
            security.build_report(["distribution"], {key: decision("verified")})
        with self.assertRaises(ValueError):
            security.build_report(["services"])

    def test_duplicate_or_incomplete_register(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "invalid.json"
            path.write_text('{"key":1,"key":2}', encoding="utf-8")
            with self.assertRaises(ValueError):
                security.read_json(path)
            for field, bad in (("id", "v5.0.0-1.1.2"), ("id", "v5.0.0-99.9.9"),
                               ("level", 3), ("rationale", ""), ("directives", []),
                               ("risks", ["API11:2023"]), ("profile", "baseline")):
                doc = security.load_controls()
                doc["controls"][0][field] = bad
                path.write_text(json.dumps(doc), encoding="utf-8")
                with self.assertRaises(ValueError):
                    security.build_report(ALL, controls=path)


def run_go():
    if subprocess.check_output(["gofmt1.26", "-l", "."], cwd=FIXTURE, text=True):
        raise ValueError("The security fixture is not formatted with the module formatter")
    command = ["go", "test", "-json", "-race", "-count=1", "."]
    result = subprocess.run(command, cwd=FIXTURE, text=True, stdout=subprocess.PIPE)
    if result.returncode:
        sys.stderr.write(result.stdout)
        raise SystemExit(result.returncode)
    events = [json.loads(line) for line in result.stdout.splitlines()]
    passed = {e["Test"] for e in events if "Test" in e and e["Action"] == "pass"}
    if any(e["Action"] in {"skip", "fail"} for e in events):
        raise ValueError("Skipped or failed security test")
    cases = {test for test in passed if not any(p.startswith(test + "/") for p in passed)}
    groups = {}
    for battery, n in (("B14", 9), ("B15", 17), ("B16", 10)):
        group = sorted(case for case in cases if case.startswith("Test" + battery))
        if len(group) != n:
            raise ValueError(f"Expected {n} cases for {battery}, found {group}")
        groups[battery] = group
    if len(cases) != sum(map(len, groups.values())):
        raise ValueError("Unclassified security case")
    return {"command": command, "cases": groups}


def main():
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(Mapping)
    result = unittest.TextTestRunner(verbosity=0).run(suite)
    if not result.wasSuccessful():
        raise SystemExit(1)
    report = run_go()
    files = [Path(__file__).resolve(), ROOT / "tools/security.py", security.REGISTER,
             FIXTURE / "go.mod", *sorted(FIXTURE.glob("*.go"))]
    report.update({
        "status": "passed",
        "go": subprocess.check_output(["go", "version"], text=True).strip(),
        "registerTests": result.testsRun,
        "controls": COUNTS,
        "sha256": {str(path.relative_to(ROOT)): hashlib.sha256(path.read_bytes()).hexdigest()
                   for path in files},
    })
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
