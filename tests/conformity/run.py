# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B23–24, B26, B32 and B33. Exercise release evidence, CLI scope and typed checks."""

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
        self.policy = root / "trusted.json"
        self.reviewer = self.key("reviewer")
        self.runner = self.key("runner")
        c.save(self.policy, dict(owners=["Ada"], reviewers={"Bob": self.reviewer},
                                  runners={"dedicated-amd64": self.runner}))
        self.trust, digest = c.policy(self.policy)
        self.context = {"revision": "a" * 40, "manifest": self.config["sha256"], "policy": digest,
                        "target": "linux/amd64", "standard": register["version"], "subject": "c"*64,
                        "go": "1.26.12", "tags": "", "cgo": "1", "modules": source["modules"],
                        "tools": {"go": "d"*64}, "inputs": {"docs/directives.json": "b"*64}}
        note = root / "fixture.txt"
        note.write_text("Synthetic decision for testing only.")
        binding = {"file": note.name, "sha256": c.digest(note)}
        decision = dict(binding, reviewer="Bob", owner="Ada", date=datetime.now(timezone.utc).date().isoformat(),
                        expires=(datetime.now(timezone.utc).date() + timedelta(days=2)).isoformat(),
                        reason="Test only", decision="verified")
        records = {rule["id"]: copy.deepcopy(decision) for rule in register["directives"]
                   if set(rule["profiles"]) & set(self.config["profiles"])}
        phase = dict(durationNs=1000000000, operations=1000, errors=0, timeouts=0, latencyNs=[[150, 1000]],
                     allocatedBytes=2048, allocations=8, liveBytes=10, scannableBytes=4, gcCycles=0,
                     gcCPUSeconds=0, runtimeBytes=80, rssBytes=90, cgroupBytes=140,
                     peakRSSBytes=100, peakCgroupBytes=160, peakExternalBytes=0)
        self.trials = [dict(id=str(i), job="j1", started=f"2026-01-01T00:0{i}:00Z",
                            input="0"*64, ledger={}, phases={k: copy.deepcopy(phase) for k in c.PHASES})
                       for i in range(10)]
        self.work = {"runner": "dedicated-amd64"}
        self.raw = dict(runner=self.work["runner"], load=self.config["workloads"]["ingest"]["load"],
                        context=self.context.copy(), workload="ingest", trials=self.trials,
                        environment=dict(hardware="probe", runtime="Go", isolation="mock", sampling="phase"))
        trace = {"REQ-17": [dict(module=".", symbol="Read", owner="Ada",
                                 verification="TestLimit", evidence="GOV-09")]}
        self.packet = dict(version=4, context=self.context.copy(), records=records,
                           workloads={"ingest": self.work}, trace=trace, ledger={})
        self.bind_trials()

    def key(self, filename):
        path = self.root / filename
        subprocess.run(["ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", path], check=True)
        return " ".join(path.with_suffix(".pub").read_text().split()[:2])

    def sign(self, path, key, namespace, filename):
        signed = subprocess.run(["ssh-keygen", "-Y", "sign", "-q", "-f", self.root / key, "-n", namespace],
                                input=path.read_bytes(), stdout=subprocess.PIPE, check=True)
        (self.root / filename).write_bytes(signed.stdout)

    def bind_trials(self):
        raw = self.root / "measurements.json"
        c.save(raw, self.raw)
        self.work.update(file=raw.name, sha256=c.digest(raw))
        self.sign(raw, "runner", "gdcs-workload", "measurements.json.sig")

    def test_mismatched_measurements(self):
        self.raw["context"]["subject"] = "a"*64
        self.bind_trials()
        with self.assertRaisesRegex(ValueError, "Mismatched workload"):
            self.evaluate()

    def test_changed_attachment(self):
        self.evaluate()
        c.snapshot(self.root)
        (self.root / "measurements.json").write_text("{}")
        with self.assertRaisesRegex(ValueError, "altered evidence"):
            c.snapshot(self.root)

    def evaluate(self, sign=True):
        packet = self.root / "evidence.json"
        c.save(packet, self.packet)
        if sign:
            self.sign(packet, "reviewer", "gdcs-review", "approval-Bob.sig")
        return c.evaluate(self.config, self.context, self.root, self.root, self.trust, c.digest(packet))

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
        self.trials[0]["phases"]["drain"]["peakRSSBytes"] = 10**10
        self.bind_trials()
        self.assertEqual(self.evaluate(), ["MEM-09"])
        self.work["runner"] = "untrusted"
        with self.assertRaisesRegex(ValueError, "runner"):
            self.evaluate()
        self.work["runner"] = "dedicated-amd64"
        self.trials.pop()
        self.bind_trials()
        with self.assertRaisesRegex(ValueError, "declared trial count"):
            self.evaluate()

    def test_approval_is_bound(self):
        self.assertEqual(self.evaluate(), [])
        self.packet["records"]["GOV-04"]["reason"] = "altered"
        with self.assertRaisesRegex(ValueError, "signature"):
            self.evaluate(sign=False)
        self.trust["reviewers"]["Bob"] = self.runner
        with self.assertRaisesRegex(ValueError, "signature"):
            self.evaluate()
        policy = c.load(self.policy)
        policy["reviewers"]["Bob"] = self.runner
        c.save(self.policy, policy)
        with self.assertRaisesRegex(ValueError, "Duplicate signing key"):
            c.policy(self.policy)

    def test_runner_binding(self):
        raw = self.root / "measurements.json"
        self.trials[0]["job"] = "changed-job"
        c.save(raw, self.raw)
        self.work["sha256"] = c.digest(raw)
        with self.assertRaisesRegex(ValueError, "signature"):
            self.evaluate()
        self.bind_trials()
        self.trust["runners"].clear()
        with self.assertRaisesRegex(ValueError, "Untrusted"):
            self.evaluate()

    def test_scope_and_trace(self):
        self.assertEqual(self.evaluate(), [])
        result = c.load(self.root / "conformity.json")
        self.assertEqual(result["reverseTrace"]["."]["Read"], ["REQ-17"])
        link = self.packet["trace"]["REQ-17"][0]
        for change in ({"module": "unshipped"}, {"owner": "other"}, {"evidence": "MISSING"},
                       {"verification": ""}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.packet["trace"]["REQ-17"] = [{**link, **change}]
                self.evaluate()
        self.packet["trace"].clear()
        with self.assertRaises(ValueError):
            self.evaluate()
        source = c.load(self.manifest)
        del source["profileReasons"]["external-memory"]
        c.save(self.manifest, source)
        with self.assertRaises(ValueError):
            c.manifest(self.manifest, [], True)

    def test_trial_identity(self):
        self.trials[-1]["id"] = self.trials[0]["id"]
        self.bind_trials()
        with self.assertRaisesRegex(ValueError, "Duplicate launch"):
            self.evaluate()
        self.trials[-1]["id"] = "other"
        del self.trials[-1]["phases"]["startup"]
        self.bind_trials()
        with self.assertRaises(ValueError):
            self.evaluate()

    def test_hard_vs_statistical(self):
        phase = self.trials[0]["phases"]["burst"]
        phase.update(durationNs=5000000000, latencyNs=[[150, 989], [6000000, 11]])
        self.bind_trials()
        self.assertEqual(self.evaluate(), ["MEM-09"])
        limits = c.load(self.root / "conformity.json")["workloads"]["ingest"]["limits"]
        self.assertEqual(limits["p99Ns"]["observed"], 6000000)
        self.assertEqual(limits["minOpsPerSecond"]["observed"], 200)
        self.config["workloads"]["ingest"]["median"] = ["p99Ns", "minOpsPerSecond"]
        self.assertEqual(self.evaluate(), [])
        phase["timeouts"] = 1
        self.bind_trials()
        self.assertEqual(self.evaluate(), ["MEM-09"])

    def test_raw_phase(self):
        phases = self.trials[0]["phases"]
        for change in ({"durationNs": 0}, {"peakRSSBytes": 0}, {"gcCPUSeconds": -1},
                       {"operations": 10, "latencyNs": [[1, 10]]}, {"latencyNs": [[1, 999]]},
                       {"latencyNs": [[1, 300], [1, 700]]}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                c.measure(dict(phases, steady={**phases["steady"], **change}), 1000)
        del phases["burst"]["scannableBytes"]
        with self.assertRaises(ValueError):
            c.measure(phases, 1000)

    def test_adapter_without_general_workload(self):
        source = c.load(self.manifest)
        source.update(profiles=["baseline", "external-memory"], workloads={}, adapters=["example/adapter"])
        c.save(self.manifest, source)
        with self.assertRaises(ValueError):
            c.manifest(self.manifest, [], True)
        key = source["adapters"][0]
        source["envelopes"][key] = dict(quotaBytes=20, peakRSSBytes=100, peakCgroupBytes=160)
        c.save(self.manifest, source)
        env = c.manifest(self.manifest, [], True)["envelopes"]
        row = dict(initialBytes=0, finalBytes=0, reservedBytes=40, releasedBytes=40, peakBytes=20,
                   peakRSSBytes=90, peakCgroupBytes=130, openBorrows=0, uncertainReleases=0)
        self.assertEqual(c.ledger(env, {key: row}), set())
        for field in ("openBorrows", "uncertainReleases", "finalBytes", "releasedBytes"):
            self.assertEqual(c.ledger(env, {key: dict(row, **{field: 1})}), {"MEM-12"})
        self.assertEqual(c.ledger(env, {key: dict(row, peakBytes=21)}), {"MEM-13"})
        with self.assertRaises(ValueError):
            c.ledger(env, {})

    def test_failure_precedence(self):
        del self.packet["records"]["CON-01"]
        self.packet["records"]["GOV-04"]["decision"] = "failed"
        self.assertEqual(self.evaluate(), ["GOV-04"])
        report = c.load(self.root / "conformity.json")
        self.assertEqual(report["status"], "findings")
        self.assertEqual(report["missing"], ["CON-01"])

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
        c.save(self.manifest, {**c.load(self.manifest), "version": 3})
        self.assertEqual(c.manifest(self.manifest, [], False)["version"], 3)
        with self.assertRaisesRegex(ValueError, "version 4"):
            c.manifest(self.manifest, [], True)
        self.manifest.write_text('{"version":3,"version":2}')
        with self.assertRaisesRegex(ValueError, "Duplicate"):
            c.manifest(self.manifest, [], True)


if __name__ == "__main__":
    unittest.main(verbosity=2)
