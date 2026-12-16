# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B23 and B24. Exercise packet semantics, CLI scope and typed boundary checks."""

import copy
from datetime import datetime, timezone, timedelta
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tools"))
import conformity as c


class Policy(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = root = Path(temp.name)
        self.manifest = root / ".gdcs.json"
        source = c.load(ROOT / "docs/project.example.json")
        c.save(self.manifest, source)
        self.config = c.manifest(self.manifest, [], True)
        register = c.load(ROOT / "docs/directives.json")
        self.context = {"revision": "a" * 40, "manifest": self.config["sha256"]}
        note = root / "fixture.txt"
        note.write_text("Synthetic decision for testing only.")
        binding = {"file": note.name, "sha256": c.digest(note)}
        decision = dict(binding, reviewer="Bob", owner="Ada", date=datetime.now(timezone.utc).date().isoformat(),
                        expires=(datetime.now(timezone.utc).date() + timedelta(days=2)).isoformat(),
                        reason="Test only", decision="verified")
        records = {rule["id"]: copy.deepcopy(decision) for rule in register["directives"]
                   if set(rule["profiles"]) & set(self.config["profiles"])}
        self.work = dict(binding, runner="dedicated-amd64", controlled=True,
                         trials=[dict(peakRSSBytes=100, peakCgroupBytes=160, p99Ns=150,
                                      minOpsPerSecond=100000) for _ in range(10)])
        self.packet = dict(context=self.context.copy(), records=records, workloads={"ingest": self.work})

        self.bind_trials()

    def bind_trials(self):
        raw = self.root / "measurements.json"
        c.save(raw, {"runner": self.work["runner"], "load": self.config["workloads"]["ingest"]["load"],
                     "context": self.context, "workload": "ingest", "trials": self.work["trials"]})
        self.work.update(file=raw.name, sha256=c.digest(raw))

    def test_mismatched_measurements(self):
        self.work["trials"][0]["peakRSSBytes"] += 1
        with self.assertRaisesRegex(ValueError, "Mismatched workload"):
            self.evaluate()

    def test_changed_attachment(self):
        self.evaluate()
        c.snapshot(self.root)
        (self.root / "measurements.json").write_text("{}")
        with self.assertRaisesRegex(ValueError, "altered evidence"):
            c.snapshot(self.root)

    def evaluate(self):
        c.save(self.root / "evidence.json", self.packet)
        return c.evaluate(self.config, self.context, self.root, self.root)

    def test_gap_separation(self):
        self.assertEqual(self.evaluate(), [])
        gaps = c.load(self.root / "security-gaps.json")
        self.assertEqual(gaps["counts"]["missing"], 284)
        self.assertEqual(gaps["status"], "incomplete")
        self.assertEqual(c.load(self.root / "conformity.json")["status"], "passed")

    def test_bad_proof(self):
        for change in ({"reviewer": "ADA"}, {"expires": datetime.now(timezone.utc).date().isoformat()},
                       {"sha256": "0"*64}, {"file": "../other"}, {"decision": "deviation"},
                       {"decision": "inapplicable"}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                before = self.packet["records"]["GOV-04"]
                self.packet["records"]["GOV-04"] = {**before, **change}
                try:
                    self.evaluate()
                finally:
                    self.packet["records"]["GOV-04"] = before

    def test_missing(self):
        del self.packet["records"]["CON-01"]
        with self.assertRaisesRegex(ValueError, "Missing evidence"):
            self.evaluate()
        self.assertEqual(c.load(self.root / "conformity.json")["status"], "incomplete")

    def test_revision(self):
        self.packet["context"]["revision"] = "b"*40
        with self.assertRaisesRegex(ValueError, "context"):
            self.evaluate()

    def test_budget(self):
        self.work["trials"][0]["peakRSSBytes"] = 10**10
        self.bind_trials()
        self.assertEqual(self.evaluate(), ["MEM-09"])
        self.work["controlled"] = False
        with self.assertRaisesRegex(ValueError, "runner"):
            self.evaluate()
        self.work["controlled"] = True
        self.work["trials"].pop()
        self.bind_trials()
        with self.assertRaisesRegex(ValueError, "ten independent"):
            self.evaluate()

    def test_required_deviation(self):
        self.packet["records"]["NAM-01"].update(decision="deviation", deviation=dict(
            id="DEV-09", risk="confusion", scope="adapter", alternatives="rename",
            compensation="mapping table"))
        self.assertEqual(self.evaluate(), [])

    def test_ambiguous_scope(self):
        for change in ({"profiles": []}, {"profiles": ["baseline", "typo"]}, {"bogus": True},
                       {"exclusions": {"ID-00": "unknown"}}, {"profiles": ["baseline"]}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                c.save(self.manifest, {**c.load(ROOT / "docs/project.example.json"), **change})
                c.manifest(self.manifest, [], True)

    def test_analysis(self):
        (self.root / "go.mod").write_text("module example.org/study\n\ngo 1.26.0\n")
        (self.root / "x.go").write_text('package study\nimport (rt "runtime"; "syscall")\n'
                                         'var g = rt.GC\nvar m = syscall.Mmap\n')
        prefix = self.root / "check"
        self.assertEqual(c.boundary(self.root, {}, [], prefix), ["MEM-11", "MEM-14"])
        self.assertEqual(len(c.load(prefix.with_suffix(".sarif"))["runs"][0]["results"]), 2)
        scoped = {"adapters": ["example.org/study"], "tuning": ["example.org/study"]}
        self.assertEqual(c.boundary(self.root, scoped, [], None), [])
        (self.root / "x.go").write_text("package study\nfunc GC() {}\nvar use = GC\n")
        self.assertEqual(c.boundary(self.root, {}, [], None), [])

    def test_upgrade(self):
        for path in (ROOT / "tests/projects/testdata/count").glob("*"):
            shutil.copy(path, self.root)
        shutil.copy(ROOT / ".golangci.yml", self.root)
        subprocess.run(["git", "init", "-q"], cwd=self.root, check=True)
        for args, expected in ((["--layout"], 0), (["--conformity", "--layout"], 2),
                               (["--conformity", "--cross"], 2), (["--report-dir", "reports"], 0)):
            result = subprocess.run([sys.executable, ROOT / "tools/check-go.py", *args],
                                    cwd=self.root, capture_output=True, text=True)
            self.assertEqual(result.returncode, expected, result.stdout + result.stderr)
        self.assertEqual(c.load(self.root / "reports/summary.json")["assessment"], "checks")
        self.assertEqual(c.load(self.root / "reports/security-gaps.json")["counts"]["missing"], 284)
        self.manifest.write_text('{"version":3,"version":2}')
        with self.assertRaisesRegex(ValueError, "Duplicate"):
            c.manifest(self.manifest, [], True)


if __name__ == "__main__":
    unittest.main(verbosity=2)
