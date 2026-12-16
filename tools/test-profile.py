#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B03. Compile paired controls and check the actual diagnostic inventory."""

from collections import Counter
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from diagnostics import directives

PINS = json.loads(Path(__file__).with_name("toolchain.json").read_text())
PROFILE = Path(__file__).resolve().parent.parent / ".golangci.yml"

# Each entry has the rule, analyzer, optional diagnostic code, passing control,
# and a single edit producing the defect. Only these synthetic files are formatted.
CASES = {
    "doc": ("DOC-01", "revive", "exported", """
// MissingDoc returns a constant.
func MissingDoc() int { return 3 }
""", "// MissingDoc returns a constant.", ""),
    "discard": ("ERR-01", "errcheck", "", """
import "strconv"
// Discard parses a number.
func Discard(s string) int {
    n, err := strconv.Atoi(s)
    if err != nil { return 0 }
    return n
}
""", "err := strconv.Atoi(s)\n    if err != nil { return 0 }", "_ := strconv.Atoi(s)"),
    "assertion": ("ERR-02", "errcheck", "", """
// Assert extracts a string.
func Assert(v any) string {
    s, ok := v.(string)
    if !ok { return "" }
    return s
}
""", ", ok := v.(string)\n    if !ok { return \"\" }", " := v.(string)"),
    "lock": ("CON-02", "govet", "lock", """
import "sync"
// Copy attempts to acquire a lock.
func Copy(mu *sync.Mutex) bool { return mu.TryLock() }
""", "*sync.Mutex", "sync.Mutex"),
    "nilmap": ("DAT-04", "staticcheck", "SA5000", """
// Store records a count.
func Store() {
    counts := make(map[string]int)
    counts["a"] = 1
}
""", "counts := make(map[string]int)", "var counts map[string]int"),
    "convert": ("NUM-02", "gosec", "G115", """
// Narrow converts a bounded value.
func Narrow(n int64) uint16 {
    if n < 0 || n > 65535 { return 0 }
    return uint16(n)
}
""", "if n < 0 || n > 65535 { return 0 }", ""),
    "enum": ("CTL-03", "exhaustive", "", """
type state uint8
const (
    idle state = iota
    busy
    failed
)
// StateName names a state.
func StateName(s state) string {
    switch s {
    case idle: return "idle"
    case busy: return "busy"
    case failed: return "failed"
    default: return "unknown"
    }
}
""", 'case failed: return "failed"', ""),
    "boundary": ("SYS-01", "depguard", "", """
import "strconv"
// Width returns the size of an integer.
func Width() uintptr { return strconv.IntSize / 8 }
""", 'import "strconv"\n// Width returns the size of an integer.\nfunc Width() uintptr { return strconv.IntSize / 8 }',
        'import "unsafe"\n// Width returns the size of an integer.\nfunc Width() uintptr { return unsafe.Sizeof(int(0)) }'),
    "panic": ("CTL-05", "forbidigo", "", """
// Stop ends processing.
func Stop() { return }
""", "return }", 'panic("invalid state") }'),
    "init": ("API-03", "gochecknoinits", "", """
var ready bool
// Ready reports startup.
func Ready() bool { return ready }
// Start prepares the sample.
func Start() { ready = true }
""", "func Start()", "func init()"),
    "waiver": ("GOV-03", "nolintlint", "", """
import "strconv"
// Skip returns zero on invalid input.
func Skip(s string) int {
    n, _ := strconv.Atoi(s) //nolint:errcheck // DEV-017 demonstrates fixture policy.
    return n
}
""", " // DEV-017 demonstrates fixture policy.", ""),
    "assign": ("CTL-01", "ineffassign", "", """
// Result returns an adjusted value.
func Result() int {
    x := 1
    x += 2
    return x
}
""", "x += 2", "x = 2"),
    "dead": ("CTL-01", "unused", "", """
// Unused returns a default.
func Unused() int { return 0 }
""", "func Unused", "func unused"),
    "directive": ("DOC-04", "gocheckcompilerdirectives", "", """
//go:generate echo local

// Inline returns its argument.
func Inline(x int) int { return x }
""", "//go:generate echo local", "//go:genrate echo local"),
    "ordinal": ("CTL-03", "iotamixing", "", """
// First and Second are indices.
const (
    First = iota
    Second
)
""", "Second\n)", "Second = 5\n)"),
    "index": ("DAT-06", "gocritic", "offBy1", """
// Last returns the tail of a nonempty slice.
func Last(s []int) int { return s[len(s)-1] }
""", "len(s)-1", "len(s)"),
    "compare": ("ERR-04", "errorlint", "", """
import "io"
import "errors"
// AtEnd tests a sentinel.
func AtEnd(err error) bool { return errors.Is(err,io.EOF) }
""", 'import "errors"\n// AtEnd tests a sentinel.\nfunc AtEnd(err error) bool { return errors.Is(err,io.EOF) }',
        '// AtEnd tests a sentinel.\nfunc AtEnd(err error) bool { return err == io.EOF }'),
    "nil": ("ERR-03", "nilerr", "", """
// Do forwards a failure.
func Do(f func() error) error {
    err := f()
    if err != nil { return err }
    return nil
}
""", "return err", "return nil"),
    "wrong": ("ERR-03", "nilnesserr", "", """
// Twice executes two steps.
func Twice(f func() error) error {
    err := f()
    if err != nil { return err }
    other := f()
    if other != nil { return other }
    return nil
}
""", "return other", "return err"),
    "spread": ("DAT-02", "asasalint", "", """
func count(args ...interface{}) int { return len(args) }
// Size counts its arguments.
func Size(args ...interface{}) int { return count(args...) }
""", "count(args...)", "count(args)"),
    "duration": ("NUM-06", "durationcheck", "", """
import "time"
// Scale adjusts a duration.
func Scale(d time.Duration) time.Duration { return d * 2 }
""", "d * 2", "d * time.Second"),
    "slice": ("DAT-02", "makezero", "", """
// Build populates a slice.
func Build() []int {
    out := make([]int,0,1)
    out = append(out,1)
    return out
}
""", "int,0,1", "int,1"),
    "response": ("NET-03", "bodyclose", "", """
import "net/http"
// Fetch requests a resource.
func Fetch(client *http.Client) error {
    resp, err := client.Get("https://example.org/")
    if err != nil { return err }
    return resp.Body.Close()
}
""", "return resp.Body.Close()", "_ = resp.StatusCode\n    return nil"),
    "destination": ("NET-04", "gosec", "G704", """
import "net/http"
// Request contacts the peer and closes the body.
func Request(client *http.Client, req *http.Request) error {
    resp, err := client.Get("https://example.org/")
    if err != nil { return err }
    return resp.Body.Close()
}
""", 'client.Get("https://example.org/")', 'client.Do(req)'),
    "rows": ("RES-05", "rowserrcheck", "", """
import "database/sql"
// Query reads rows.
func Query(db *sql.DB) (err error) {
    rows,err := db.Query("SELECT 1")
    if err != nil { return err }
    defer func() { if e := rows.Close(); e != nil { err = e } }()
    return rows.Err()
}
""", "return rows.Err()", "return nil"),
    "statement": ("RES-05", "sqlclosecheck", "", """
import "database/sql"
// Prepare prepares a query.
func Prepare(db *sql.DB) (err error) {
    stmt,err := db.Prepare("SELECT 1")
    if err != nil { return err }
    defer func() { err = stmt.Close() }()
    return nil
}
""", "defer func() { err = stmt.Close() }()", "_ = stmt"),
    "context": ("CTX-02", "contextcheck", "", """
import "context"
func poll(ctx context.Context) error { return ctx.Err() }
// Poll checks cancellation.
func Poll(ctx context.Context) error { return poll(ctx) }
""", "return poll(ctx)", "return poll(context.Background())"),
    "shadow": ("NAM-03", "predeclared", "", """
// Length reports a size.
func Length(size int) int { return size }
""", "size int) int { return size", "len int) int { return len"),
    "bidi": ("SEC-06", "bidichk", "", """
// Direction reports direction.
func Direction() bool { return true }
""", "reports direction", "reports \u202edirection"),
    "defer": ("RES-02", "revive", "defer", """
// Repeat cycles through resources.
func Repeat(done func()) {
    for range 2 {
        done()
    }
}
""", "        done()", "        defer done()"),
}


def exercise(directory, config):
    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="",
               GOPROXY="off", GO111MODULE="on")
    root = Path(directory)

    def run(*args, expected=0):
        proc = subprocess.run(args, cwd=root, env=env, text=True,
                              stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if proc.returncode != expected:
            raise RuntimeError(
                f"{' '.join(args)} exited {proc.returncode}, expected "
                f"{expected}\n{proc.stdout}")
        return proc.stdout

    version = run("go", "env", "GOVERSION").strip().removeprefix("go")
    if version not in PINS["go"]:
        raise RuntimeError(f"Unapproved Go toolchain {version}")
    minor = version.rsplit(".", 1)[0]
    lint = "golangci-lint"
    lint_version = run(lint, "version").strip()
    if not re.search(r"\bversion v?" + re.escape(PINS[lint]) + r"(?:\s|$)", lint_version):
        raise RuntimeError(f"Unexpected {lint_version}")
    print("Go", version, lint_version, flush=True)
    (root / "go.mod").write_text(f"module example.org/profiletest\n\ngo {minor}.0\n")
    (root / "profile.yml").write_bytes(config.read_bytes())
    run(lint, "config", "verify", "-c", "profile.yml")
    (root / "sample.go").write_text("// Package sample holds test controls.\npackage sample\n")

    for broken in (False, True):
        for name, (_, _, _, source, before, after) in CASES.items():
            if source.count(before) != 1:
                raise RuntimeError("Invalid mutation " + name)
            body = source.replace(before, after) if broken else source
            (root / (name + ".go")).write_text("package sample\n" + body)
        run("gofmt", "-w", ".")
        run("go", "build", "./...")
        output = run(lint, "run", "-c", "profile.yml", "--output.json.path=findings.json",
                     "--output.text.path=stdout", "./...", expected=int(broken))
        issues = json.loads((root / "findings.json").read_text())["Issues"] or []
        if not broken:
            if issues:
                raise RuntimeError("Unexpected clean findings " + output)
            print(f"PASS  {len(CASES)} corrected controls")
            continue
        verify(issues, output)

    fixture = root / "layout.go"
    fixture.write_text('package sample\n\nimport "fmt"\n\nvar _ = fmt.Sprint\n')
    imports = "goimports" + minor
    if run(imports, "-l", fixture.name):
        raise RuntimeError("Clean goimports control rejected")
    fixture.write_text('package sample\n\nimport "fmt"\n')
    if run(imports, "-l", fixture.name).strip() != fixture.name:
        raise RuntimeError("Missed redundant import")
    print("PASS  layout.go goimports IMP-03")


def verify(issues, output):
    expected = Counter((name, tool) for name, (_, tool, *_) in CASES.items())
    expected.update([("bidi", "gosec"), ("nilmap", "govet")])
    actual = Counter((Path(i["Pos"]["Filename"]).stem, i["FromLinter"]) for i in issues)
    if expected != actual:
        raise RuntimeError(f"Missing {expected - actual}, extra {actual - expected}\n{output}")
    for name, (rule, tool, code, *_) in CASES.items():
        if not any(Path(i["Pos"]["Filename"]).stem == name and i["FromLinter"] == tool
                   and code.lower() in i["Text"].lower()
                   and rule in directives(tool, i["Text"]) for i in issues):
            raise RuntimeError(f"Expected {tool} {code} in {name}.go\n{output}")
        print(f"PASS  {name}.go {tool} {rule} {code}".rstrip())


def main():
    if len(sys.argv) > 2:
        raise SystemExit("Usage: python3 tools/test-profile.py [config.yml]")
    config = Path(sys.argv[1]).resolve() if len(sys.argv) == 2 else PROFILE
    try:
        with tempfile.TemporaryDirectory(prefix="go-profile-") as directory:
            exercise(directory, config)
    except (OSError, RuntimeError, ValueError, KeyError) as error:
        raise SystemExit(f"Profile verification failed. {error}") from error


if __name__ == "__main__":
    main()
