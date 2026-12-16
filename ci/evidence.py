# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Reconcile the recorded trials with the reported counts, independently of CI logs."""
import hashlib
import json
from pathlib import Path
import re


def read(group, compiler):
    record = json.loads(Path(f"evidence/{group}-{compiler}.json").read_text())
    if record["compiler"] != compiler:
        raise ValueError("Compiler mismatch")
    return record


def require(ok, context):
    if not ok:
        raise ValueError(context)


def text(run):
    require(run["status"] == 0, "Run did not pass")
    return "\n".join(run["output"])


for go, total in (("1.26.12", 20327865), ("1.27.5", 16950549)):
    require(read("baseline", go)["status"] == 1, "Missing baseline rejection")
    profile, study = (read(group, go) for group in ("profile", "study"))
    for file, expected in profile["sha256"].items():
        require(hashlib.sha256(Path(file).read_bytes()).hexdigest() == expected,
                f"Repeat calibration for changed {file}")
    require("PASS 15" in text(profile["examples"]), "Missing excerpt checks")
    require(len(profile["trials"]) == len(study["trials"]) == len(study["summary"]) == 3,
            "Expected three trials per compiler")
    count = 0
    for controls, project, summary in zip(profile["trials"], study["trials"], study["summary"]):
        result = text(controls)
        require("PASS  30 corrected controls" in result and result.count("PASS B02") == 16
                and result.count("PASS B08") == 8 and result.count("PASS B11") >= 8, "Control counts")
        require("PASS library version probe" in text(project["versions"]), "Missing version test")
        mutation = text(project["mutations"])
        require(mutation.count("lint_findings=0 test_rejected=true") == 3
                and mutation.count("lint_findings=1 test_rejected=true") == 1, "Mutation counts")
        log = text(project["release"])
        for run in [log, text(project["smoke"]), text(study["integrated"])]:
            require(f"PASS study projects: {go}" in run and "EXPECTED REJECTION WARNING: DATA RACE" in run
                    and run.count("Passed 4 module(s)") == summary["modules"] // 4, "Project trial")
        executions = int(re.findall(r"execs: (\d+)", log)[-1])
        require(executions == summary["execs"], "Fuzz count mismatch")
        count += executions
    require(count == total, "Unexpected fuzz execution total")
    print(go, "reconciled", count, "fuzz executions")
