#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Exercise study projects from disposable copies, with no network access."""

import argparse
import json
import os
from pathlib import Path
import resource
import shutil
import subprocess
import sys
import tempfile
import time

STUDY = Path(__file__).resolve().parent
ROOT = STUDY.parents[1]
PACKAGES = ("./cli/...", "./count/...", "./pipeline/...", "./service/...")
RACY = """package pipeline

import (
    "sync"
    "testing"
)

func TestRaceControl(t *testing.T) {
    var group sync.WaitGroup
    var shared int
    for range 2 {
        group.Go(func() { shared++ })
    }
    group.Wait()
    t.Log(shared)
}
"""
RESTRICTED = """package pipeline

import "unsafe"

func init() {}

// Width calculates an integer width.
func Width(x int) uintptr { return unsafe.Sizeof(x) }

// Stop causes an unrecoverable caller error.
func Stop() { panic("test control") }

// Debug prints a diagnostic.
func Debug() { println("test control") }

// Intercept captures a panicking value.
func Intercept() any { return recover() }
"""


def run(cwd, *cmd, fail_with="", **settings):
    start = time.monotonic()
    print("+", " ".join(cmd), settings or "", flush=True)
    proc = subprocess.run(cmd, cwd=cwd, text=True, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT, timeout=600,
                          env={**os.environ, **settings})
    if fail_with:
        if proc.returncode != 1 or fail_with not in proc.stdout:
            raise SystemExit(f"Expected status 1 and {fail_with!r}, got "
                             f"{proc.returncode}\n{proc.stdout}")
        print("EXPECTED REJECTION", fail_with)
    else:
        print(proc.stdout.strip())
        if proc.returncode != 0:
            raise SystemExit(f"Command exited {proc.returncode}")
    print(f"elapsed={time.monotonic() - start:.3f}s", flush=True)
    return proc.stdout.strip()


def controls(project, conformity):
    # Each single edit must be detected by its specific test, then reversed.
    for path, before, after, test, message in (
        ("count/count.go", "s, 10, 16", "s, 10, 32", "TestCount", "invalid count"),
        ("cli/main.go", "n != len(wire)", "n > len(wire)", "TestCLI", "short write passed"),
        ("service/service.go", "MaxBytes+1", "MaxBytes", "TestValidation",
         "unexpected body read budget"),
        ("pipeline/pipeline.go", "slices.Clone(payload)", "payload",
         "TestLookup", "copy aliases input"),
    ):
        fixture = project / path
        original = fixture.read_text()
        if original.count(before) != 1:
            raise SystemExit("Stale mutation control: " + path)
        changed = original.replace(before, after)
        if test == "TestLookup":
            changed = changed.replace('\t"slices"\n', '')
        fixture.write_text(changed)
        run(fixture.parent, "go", "test", "-count=1", "-run", "^" + test + "$",
            fail_with=message)
        fixture.write_text(original)

    race = project / "pipeline/race_test.go"
    race.write_text(RACY)
    run(race.parent, "go", "test", "-race", "-count=1", "-run", "^TestRaceControl$",
        fail_with="WARNING: DATA RACE")
    race.unlink()
    if conformity:
        restricted = project / "pipeline/forbidden.go"
        restricted.write_text(RESTRICTED)
        run(restricted.parent, "gofmt", "-w", restricted.name)
        run(restricted.parent, "go", "build", "./...")
        report = project.parent / "restricted.json"
        run(restricted.parent, "golangci-lint", "run", "-c", "../.golangci.yml",
            "--output.json.path=" + str(report), "./...", fail_with="forbidigo")
        findings = json.loads(report.read_text())["Issues"]
        # Declared calls are built only. Their source is never executed.
        actual = {(f["FromLinter"], f["Pos"]["Line"]) for f in findings
                  if Path(f["Pos"]["Filename"]).name == restricted.name}
        required = {("depguard", 3), ("gochecknoinits", 5),
                    ("forbidigo", 11), ("forbidigo", 14), ("forbidigo", 17)}
        if required != actual:
            raise SystemExit(f"Unexpected restrictions: {actual ^ required}\n{findings}")
        print("B07 restricted constructs:", sorted(actual))
        restricted.unlink()


def workspace(folder, minor, conformity):
    project = shutil.copytree(STUDY / "testdata", folder / f"workspace-{minor}")
    if minor == "1.27":
        for path in [project / "go.work", *project.glob("*/go.mod")]:
            path.write_text(path.read_text().replace("go 1.26.0", "go 1.27.0"))
    if conformity:
        shutil.copy(ROOT / ".golangci.yml", project)
        run(project, "git", "init", "-q", "-b", "main")
        run(project, "git", "add", ".")
    return project


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--release", action="store_true", help="100 stress runs and 60 s fuzz")
    parser.add_argument("--conformity", action="store_true", help="also require the GDCS profile")
    args = parser.parse_args()
    start = time.monotonic()
    os.environ.update(GOTOOLCHAIN="local", GOFLAGS="", GOWORK="auto", GOPROXY="off",
                      GOENV="off", GOMAXPROCS="4", CGO_ENABLED="1")
    with tempfile.TemporaryDirectory(prefix="projects-") as tmp:
        folder = Path(tmp)
        compiler = run(folder, "go", "env", "GOVERSION").removeprefix("go")
        versions = json.loads((ROOT / "tools/toolchain.json").read_text())["go"]
        if compiler not in versions:
            raise SystemExit("Unexpected toolchain " + compiler)
        native = compiler.rsplit(".", 1)[0]
        for minor in ("1.26", "1.27"):
            project = workspace(folder, minor, args.conformity)
            print(f"B10 compiler={compiler} language={minor}", flush=True)
            if minor > native:
                run(project, "go", "test", *PACKAGES, fail_with="requires go >= 1.27.0")
                continue
            run(project, "go", "test", "-count=1", "-timeout=60s", *PACKAGES)
            run(project, "go", "test", "-count=1", "-race", "-timeout=60s", *PACKAGES)
            if args.conformity:
                run(project, sys.executable, str(ROOT / "tools/check-go.py"),
                    "--report-dir", str(folder / ("reports-" + minor)))
            if minor != native:
                continue
            print("B04 B05 B06 B07 mutations, stress and fuzz")
            controls(project, args.conformity)
            count = "100" if args.release else "5"
            run(project / "pipeline", "go", "test", "-race", "-count=" + count,
                "-timeout=60s", "-run", "^Test(Drain|Cancel)$")
            duration = "60s" if args.release else "1000x"
            run(project / "count", "go", "test", "-run", "^$", "-fuzz", "^FuzzParse$",
                "-fuzztime=" + duration, "-parallel=2")
            print("B09 target builds, no cross-target execution")
            for system, arch in (("linux", "386"), ("linux", "arm64"), ("js", "wasm")):
                run(project, "go", "build", *PACKAGES, GOOS=system, GOARCH=arch,
                    CGO_ENABLED="0")
    peak = resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss
    print(f"PASS study projects: {compiler} wall={time.monotonic() - start:.3f}s "
          f"max_child_RSS={peak}KiB")


if __name__ == "__main__":
    main()
