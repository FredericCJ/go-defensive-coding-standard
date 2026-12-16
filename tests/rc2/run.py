# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Run isolated contract tests, then mutate independent cases in a disposable copy."""

from collections import defaultdict
import json
from pathlib import Path
import shutil
import subprocess
import tempfile


FIXTURE = Path(__file__).resolve().parent / "testdata"

# Fixture, test name, precise rejection, unique old text, replacement.
# All edits target distinct assertions. Keep the unmodified controls in both runs.
MUTATIONS = (
    ("language_test", "B25Evaluation", "CTL-07 snapshot",
     "start := offset\n\tfield := next()", "field := next()\n\tstart := offset"),
    ("language_test", "B25Octal", "NUM-07 token set",
     '"01234567_"', '"01234567"'),
    ("language_test", "B26Parameters", "API-07 parameter identity",
     "info.Defs[id] == obj", "id.Name == obj.Name()"),
    ("language_test", "B26Queue", "DOC-08 terminal edge",
     'return "closed"', 'return "drain"'),
    ("language_test", "B26Scaffold", "IMP-06 variant",
     'condition = "!linux"', 'condition = "linux"'),
    ("native", "B27ForeignBuffer", "SYS-07 invalid input",
     "if C.terminated_size", "if false && C.terminated_size"),
    ("native_test", "B27Equality", "DAT-07 inconsistent key",
     "if x == 0 {", "if false {"),
    ("io_test", "B28FileViews", "RES-08 unpublished bytes",
     "if err = b.Flush(); err != nil", "if err != nil"),
    ("concurrency_test", "B29Waiters", "CON-07 predicate lost 2 2 -1",
     "for count == 0 && !closed", "if count == 0 && !closed"),
    ("concurrency_test", "B29Handoff", "CON-02 release lost",
     "mu.Unlock()\n\t\t\t\tclose(joined)", "close(joined)"),
    ("boundaries_test", "B30StartupModel", "SYS-08 malformed inventory",
     'if b.slots[1] != "reserved"', 'if false'),
    ("boundaries_test", "B31Quarantine", "SEC-13 unexpected release",
     "scan.digest != sha256.Sum256(snapshot) || ", ""),
    ("boundaries_test", "B31Grant", "SEC-14 expanded grant",
     "*s.consent == g", "s.consent.client == g.client"),
    ("boundaries_test", "B31Bridge", "SYS-06 partial update",
     'k != "theme" || !ok', "!ok"),
    ("boundaries_test", "B31Media", "NET-09 rejected media",
     "!authenticated || len(frame) != 1", "len(frame) != 1"),
    ("ledger_linux_test", "B33Accounting", "MEM-13 reservation lost",
     "o.charged = 0\n\t\treturn err", "return err"),
    ("ledger_linux_test", "B33ReleaseOutcomes", "MEM-12 unknown ownership",
     "case uncertain:\n\t\t// Do not retry", "case uncertain:\n\t\to.charged = 0 // Do not retry"),
)
UNCHANGED = {"B25ConditionalEffects", "B28UnsupportedViews", "B29Cancellation", "B33Borrowers"}


def exercise(folder, expected):
    run = subprocess.run(["go", "test", "-race", "-count=1", "-timeout=45s", "-json", "./..."],
                         cwd=folder, text=True, capture_output=True, timeout=240)
    events = [json.loads(line) for line in run.stdout.splitlines()]
    messages = defaultdict(str)
    actual = {}
    for event in events:
        name = event.get("Test", "").removeprefix("Test")
        messages[name] += event.get("Output", "")
        if name and event["Action"] in ("pass", "fail", "skip"):
            actual[name] = event["Action"]
    names = UNCHANGED | {item[1] for item in MUTATIONS}
    outcomes = {name: "fail" if name in expected else "pass" for name in names}
    if (run.returncode != int(bool(expected)) or actual != outcomes
            or "DATA RACE" in run.stdout or "panic:" in run.stdout
            or any(reason not in messages[name] for name, reason in expected.items())):
        raise SystemExit(f"Unexpected contract results {actual}\n{run.stderr}\n" + "".join(messages.values()))
    if expected:
        for name, reason in expected.items():
            print(f"EXPECTED REJECTION {name} {reason}")
    else:
        for name in sorted(actual):
            print(f"PASS contract {name}")


exercise(FIXTURE, {})
with tempfile.TemporaryDirectory() as tmp:
    copy = Path(tmp) / "contracts"
    shutil.copytree(FIXTURE, copy)
    failures = {}
    for stem, test, reason, before, after in MUTATIONS:
        path = copy / (stem + ".go")
        source = path.read_text()
        if test in failures or source.count(before) != 1:
            raise SystemExit(f"Ambiguous mutation {test}")
        path.write_text(source.replace(before, after))
        failures[test] = reason
    exercise(copy, failures)
print(f"PASS rc2 B25-B31 B33 ({len(failures) + len(UNCHANGED)} controls, {len(failures)} expected rejections)")
