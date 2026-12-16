# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Reconcile the third edition with its own release and calibration inputs."""
import hashlib
import json
from pathlib import Path
import re

import jsonschema
import memory
from record import inputs


def require(ok, condition):
    if not ok:
        raise ValueError(condition)


def read(name):
    return json.loads(Path(name).read_text())


for name in ("project", "evidence"):
    schema = read(f"docs/{name}.schema.json")
    jsonschema.Draft202012Validator.check_schema(schema)
    if name == "project":
        jsonschema.Draft202012Validator(schema).validate(read("docs/project.example.json"))

report = Path("docs/validation.md").read_text()
for go in read("tools/toolchain.json")["go"]:
    trial = read(f"evidence/release-{go}.json")
    require(trial["compiler"] == go and trial["sha256"] == inputs(), f"Repeat calibration for {go}")
    text = "\n".join(trial["output"])
    require("PASS  30 corrected controls" in text and "PASS 16 published Go excerpts" in text,
            "Missing analyzer controls")
    require(text.count("PASS B02") == 16 and text.count("PASS B08") == 8
            and text.count("PASS B11") >= 8, "Incomplete reference controls")
    require(text.count("lint_findings=0 test_rejected=true") == 3
            and text.count("lint_findings=1 test_rejected=true") == 1, "Missing mutation contrast")
    require(f"PASS study projects: {go}" in text and "EXPECTED REJECTION WARNING: DATA RACE" in text
            and "PASS library version probe" in text and "-fuzztime=60s" in text, "Incomplete study")
    require(text.count("Passed 4 module(s)") == (1 if go.startswith("1.26.") else 2), "Version matrix")
    require("Ran 19 tests" in text and "test_mismatched_measurements" in text
            and "Ran 5 tests" in text and text.count("\nOK") >= 2, "Incomplete policy evidence")
    require("PASS B25 B26 gdcscheck NUM-07 API-07" in text and "PASS rc2 B25-B31 B33 (21 controls, 17 expected rejections)" in text,
            "Incomplete v3 calibration")
    total = int(re.findall(r"execs: (\d+)", text)[-1])
    require(total > 0 and f"| {go} | {total:,} |" in report, "Incorrect fuzz count")
    security = read(f"evidence/security/{go}.json")
    require(security["status"] == "passed" and f"go{go} " in security["go"]
            and security["registerTests"] == 5
            and {k: len(v) for k, v in security["cases"].items()} == {"B14": 9, "B15": 17, "B16": 10},
            "Security matrix")
    for path, sha in security["sha256"].items():
        require(hashlib.sha256(Path(path).read_bytes()).hexdigest() == sha, f"Recheck {path}")
    print(go, "reconciled", total, "fuzz executions and 36 security cases")

# These repeat trials are independent of the original diagnostic baseline.

repeat = [memory.verify(read(f"evidence/repeat/{go}.json"), go, memory.PAIRS)
          for go in memory.IMAGES]
require(repeat[0] == repeat[1], "Repeated workload output differs across compilers")
print("Verified both repeated B17–B22 studies")
