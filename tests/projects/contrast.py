#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Compare profile lint and runtime detection on four compiling mutations."""

import json
import os
from pathlib import Path
import subprocess
import tempfile

from run import PACKAGES, run, workspace

# Mutations are independent because CLI and service both import count.
MUTATIONS = [
    ("count/count.go", "s, 10, 16", "s, 10, 32", "TestCount", "invalid count"),
    ("cli/main.go", "n != len(wire)", "n > len(wire)", "TestCLI", "short write passed"),
    ("service/service.go", "MaxBytes+1", "MaxBytes", "TestValidation", "unexpected body read budget"),
    ("pipeline/pipeline.go", "slices.Clone(payload)", "payload", "TestLookup", "copy aliases input"),
]


def lint(folder, package, output):
    proc = subprocess.run(
        ["golangci-lint", "run", "-c", ".golangci.yml",
         "--output.json.path=" + str(output), package],
        cwd=folder, text=True, capture_output=True, timeout=180)
    if proc.returncode not in (0, 1) or not output.is_file():
        raise SystemExit(f"Lint failed ({proc.returncode}): {proc.stderr}")
    issues = json.loads(output.read_text()).get("Issues") or []
    if bool(proc.returncode) != bool(issues):
        raise SystemExit("Unexpected diagnostic status")
    return issues


def main():
    os.environ.update(GOTOOLCHAIN="local", GOFLAGS="", GOWORK="auto",
                      GOPROXY="off", GOENV="off", GOMAXPROCS="4")
    with tempfile.TemporaryDirectory(prefix="contrast-") as tmp:
        root = Path(tmp)
        compiler = run(root, "go", "env", "GOVERSION")
        project = workspace(root, compiler.removeprefix("go").rsplit(".", 1)[0], True)
        run(project, "go", "test", "-count=1", *PACKAGES)
        for relative, before, after, test, message in MUTATIONS:
            path = project / relative
            package = "./" + path.parent.name + "/..."
            if lint(project, package, root / f"{test}-clean.json"):
                raise SystemExit(f"Unexpected finding in {package}")
            original = path.read_text()
            if original.count(before) != 1:
                raise SystemExit("Stale mutation control: " + relative)
            changed = original.replace(before, after)
            if test == "TestLookup":
                changed = changed.replace('\t"slices"\n', '')
            path.write_text(changed)
            run(project, "go", "build", "-o", os.devnull, package)
            findings = lint(project, package, root / f"{test}-mutated.json")
            for issue in findings:
                print(issue["FromLinter"], issue["Pos"]["Line"], issue["Text"])
            run(project, "go", "test", "-count=1", "-run", f"^{test}$", package,
                fail_with=message)
            print(f"CONTRAST {test} lint_findings={len(findings)} test_rejected=true")
            path.write_text(original)


if __name__ == "__main__":
    main()
