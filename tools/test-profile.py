#!/usr/bin/env python3
"""Exercise the project profile against temporary, standard-library-only Go code."""

import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile


LINT = "golangci-lint"
VERSION = "2.16.0"
PROFILE = Path(__file__).resolve().parent.parent / ".golangci.yml"
CLEAN = """\
// Package sample contains conformance examples.
package sample

import "strconv"

// ParseCount parses a decimal count.
func ParseCount(s string) (int, error) {
	return strconv.Atoi(s)
}
"""

# Each file must trigger the specified analyzer. Extra findings are permitted.
# The optional substring checks a specific diagnostic within the analyzer.
CASES = {
    "layout.go": ("goimports", "", """\
// Sum adds two integers.
func Sum(x,y int)int{return x+y}
"""),
    "doc.go": ("revive", "exported", """\
func MissingDoc() int {
	return 3
}
"""),
    "discard.go": ("errcheck", "", """\
import "strconv"

// Discard returns a value without checking the parse error.
func Discard(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
"""),
    "assertion.go": ("errcheck", "", """\
// Assert uses a type assertion without checking its result.
func Assert(v any) string {
	s := v.(string)
	return s
}
"""),
    "lock.go": ("govet", "lock", """\
import "sync"

// Copy passes a lock by value.
func Copy(mu sync.Mutex) bool {
	return mu.TryLock()
}
"""),
    "nilmap.go": ("staticcheck", "SA5000", """\
// Store writes through a nil map.
func Store() {
	var counts map[string]int
	counts["a"] = 1
}
"""),
    "convert.go": ("gosec", "G115", """\
// Narrow converts without checking bounds.
func Narrow(n int64) uint16 {
	return uint16(n)
}
"""),
    "enum.go": ("exhaustive", "", """\
type state uint8

const (
	idle state = iota
	busy
	failed
)

// StateName omits the failed case despite having a fallback.
func StateName(s state) string {
	switch s {
	case idle:
		return "idle"
	case busy:
		return "busy"
	default:
		return "unknown"
	}
}
"""),
    "boundary.go": ("depguard", "", """\
import "unsafe"

// Width returns the native size of an integer.
func Width() uintptr {
	return unsafe.Sizeof(int(0))
}
"""),
    "panic.go": ("forbidigo", "", """\
// Stop triggers the exceptional control-flow rule.
func Stop() {
	panic("invalid state")
}
"""),
    "init.go": ("gochecknoinits", "", """\
var ready bool

func init() {
	ready = true
}
"""),
    "waiver.go": ("nolintlint", "", """\
import "strconv"

// Skip skips the error without explaining the waiver.
func Skip(s string) int {
	n, _ := strconv.Atoi(s) //nolint:errcheck
	return n
}
"""),
}


def exercise(directory, config):
    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="",
               GOPROXY="off", GO111MODULE="on")
    root = Path(directory)
    (root / "go.mod").write_text(
        "module example.org/profiletest\n\ngo 1.27.0\n", encoding="utf-8")
    (root / "profile.yml").write_bytes(config.read_bytes())

    def run(*args, expected=0):
        proc = subprocess.run(args, cwd=root, env=env, text=True,
                              stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if proc.returncode != expected:
            raise RuntimeError(
                f"{' '.join(args)} exited {proc.returncode}, expected "
                f"{expected}\n{proc.stdout}")
        return proc.stdout

    version = run("go", "version").strip()
    if not re.search(r"go version go1\.\d+", version):
        raise RuntimeError("The go executable must be the Go toolchain.")
    if not version.startswith("go version go1.27.5 "):
        raise RuntimeError("This profile targets Go 1.27.5.")
    print(version)
    lint_version = run(LINT, "version").strip()
    if not re.search(r"\bversion v?" + re.escape(VERSION) + r"(?:\s|$)", lint_version):
        raise RuntimeError(f"Expected {LINT} {VERSION}. Found {lint_version}")
    print(lint_version)
    run(LINT, "config", "verify", "-c", "profile.yml")
    (root / "clean.go").write_text(CLEAN, encoding="utf-8")
    run("go", "build", "./...")
    run(LINT, "run", "-c", "profile.yml", "./...")
    print("PASS  clean package")

    for name, (_, _, body) in CASES.items():
        (root / name).write_text("package sample\n\n" + body, encoding="utf-8")
    # The defects must compile. The functions are never executed.
    run("go", "build", "./...")
    output = run(LINT, "run", "-c", "profile.yml",
                 "--output.json.path=findings.json", "./...", expected=1)
    report = json.loads((root / "findings.json").read_text(encoding="utf-8"))
    findings = report.get("Issues") or []
    missing = []
    for file, (tool, code, _) in CASES.items():
        matches = [
            issue for issue in findings
            if Path(issue["Pos"]["Filename"]).name == file
            and issue["FromLinter"] == tool
            and code.lower() in issue["Text"].lower()
        ]
        status = "PASS" if matches else "FAIL"
        print(f"{status}  {file:16} {tool} {code}".rstrip())
        if not matches:
            missing.append(file)
    if missing:
        raise RuntimeError(
            f"Missing expected diagnostics in {', '.join(missing)}\n"
            f"{output}\n{json.dumps(findings, indent=2)}")


def main():
    if len(sys.argv) > 2:
        raise SystemExit("Usage: python3 check-go-standard.py [config.yml]")
    config = Path(sys.argv[1]).resolve() if len(sys.argv) == 2 else PROFILE
    try:
        with tempfile.TemporaryDirectory(prefix="go-profile-") as directory:
            exercise(directory, config)
    except (OSError, RuntimeError, ValueError, KeyError) as error:
        raise SystemExit(f"Profile verification failed. {error}") from error


if __name__ == "__main__":
    main()
