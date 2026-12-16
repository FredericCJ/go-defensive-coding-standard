#!/usr/bin/env python3
"""Check a Git tree and its Go modules. Python 3.10+, standard library."""
import argparse
from pathlib import Path
import os
import re
import shutil
import subprocess
import sys

GO = "go1.27.5"
LINT = "2.16.0"
VULN = "v1.11.0"
META = {"go.mod", "go.work", "go.sum", "go.work.sum"}


def command(*args, cwd, capture=False):
    args = tuple(map(str, args))
    if not capture:
        print("+", cwd, *args, flush=True)
    return subprocess.run(args, cwd=cwd, check=True,
                          stdout=subprocess.PIPE if capture else None).stdout


def sources(root):
    names = command("git", "ls-files", "-z", "--cached", "--others",
                    "--exclude-standard", cwd=root, capture=True)
    for filename in sorted(set(names.split(b"\0")) - {b""}):
        rel = Path(os.fsdecode(filename))
        if not (rel.name.endswith(".go") or rel.name in META):
            continue
        if {"testdata", "vendor"}.intersection(rel.parts[:-1]):
            continue
        path = root / rel
        if path.is_symlink() or not path.resolve().is_relative_to(root):
            raise ValueError(f"Review symlinked Go input {rel}")
        if path.is_file():
            yield path


def text_errors(data, name):
    if data.startswith(b"\xef\xbb\xbf"):
        yield "byte order mark"
    try:
        data.decode("utf-8")
    except UnicodeDecodeError:
        yield "invalid UTF-8"
    if b"\r" in data or b"\x00" in data:
        yield "CR or NUL byte"
    if data and (not data.endswith(b"\n") or data.endswith(b"\n\n")):
        yield "expected one final LF"
    if not data and not name.endswith(".sum"):
        yield "empty source or manifest"


def layout(root, paths):
    bad = []
    gofiles = []
    for path in paths:
        raw = path.read_bytes()
        bad.extend(f"{path.relative_to(root)} — {error}"
                   for error in text_errors(raw, path.name))
        if path.name.endswith(".go"):
            gofiles.append(path)
        elif path.name in ("go.mod", "go.work"):
            kind = path.suffix[1:]
            formatted = command("go", kind, "edit", "-print", path,
                                cwd=path.parent, capture=True)
            if formatted != raw:
                bad.append(f"{path.relative_to(root)} — run go {kind} edit -fmt")
    goroot = os.fsdecode(command("go", "env", "GOROOT", cwd=root, capture=True)).strip()
    formatter = Path(goroot) / "bin" / ("gofmt.exe" if os.name == "nt" else "gofmt")
    # -l can report changes with exit status zero. Inspect its output.
    for start in range(0, len(gofiles), 32):
        changed = command(formatter, "-l", *gofiles[start:start+32],
                          cwd=root, capture=True)
        if changed:
            bad.append("Run gofmt on\n" + os.fsdecode(changed))
    if bad:
        raise ValueError("\n".join(bad))
    print(f"Layout passed for {len(paths)} files, including {len(gofiles)} Go sources.")


def tool_versions(root, full):
    version = command("go", "env", "GOVERSION", cwd=root, capture=True).decode().strip()
    if version != GO:
        raise ValueError(f"Expected {GO}, found {version}")
    print("Go", version)
    if not full:
        return
    linter = command("golangci-lint", "version", cwd=root, capture=True).decode()
    if not re.search(r"\bversion v?" + re.escape(LINT) + r"(?:\s|$)", linter):
        raise ValueError(f"Expected golangci-lint {LINT}, found {linter}")
    executable = shutil.which("govulncheck")
    if not executable:
        raise ValueError("Missing govulncheck")
    build = command("go", "version", "-m", executable, cwd=root, capture=True)
    if not any(line.split()[:3] == ["mod", "golang.org/x/vuln", VULN]
               for line in build.decode().splitlines()):
        raise ValueError(f"Expected a govulncheck build from {VULN}")
    print(linter.strip(), "govulncheck", VULN)


def snapshot(module):
    return {n: (module / n).read_bytes() if (module / n).exists() else None
            for n in ("go.mod", "go.sum")}


def check_module(root, module, tags, cross):
    conf = root / ".golangci.yml"
    def run(*args):
        command(*args, cwd=module)
    flags = [f"-tags={tags}"] if tags else []
    lint_tags = [f"--build-tags={tags}"] if tags else []
    before = snapshot(module)
    run("go", "env", "GOOS", "GOARCH", "CGO_ENABLED")
    run("go", "mod", "tidy", "-diff")
    run("go", "mod", "verify")
    run("golangci-lint", "config", "verify", "-c", conf)
    run("golangci-lint", "run", "-c", conf, *lint_tags, "./...")
    run("go", "build", "-mod=readonly", *flags, "-o", os.devnull, "./...")
    if not cross:
        run("go", "test", "-count=1", "-mod=readonly", *flags, "./...")
        run("go", "test", "-race", "-count=1", "-mod=readonly", *flags, "./...")
    run("govulncheck", "-test", *flags, "./...")
    if snapshot(module) != before:
        raise ValueError(f"Module metadata changed in {module}")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--module", action="append", help="relative path, repeatable")
    p.add_argument("--tags", default="", help="comma-separated build tags")
    jobs = p.add_mutually_exclusive_group()
    jobs.add_argument("--layout", action="store_true", help="file checks only")
    jobs.add_argument("--cross", action="store_true", help="skip execution of tests")
    opts = p.parse_args()
    if opts.layout and (opts.module or opts.tags):
        p.error("layout always covers the complete Git tree")
    root = Path.cwd().resolve()
    top = command("git", "rev-parse", "--show-toplevel", cwd=root, capture=True)
    if Path(os.fsdecode(top).strip()).resolve() != root:
        p.error("run at the Git repository root")
    os.environ.update(GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="", GO111MODULE="on")
    paths = list(sources(root))
    if not paths:
        raise ValueError("No Go inputs found")
    tool_versions(root, not opts.layout)
    layout(root, paths)
    if opts.layout:
        return
    found = {p.parent for p in paths if p.name == "go.mod"}
    selected = {(root / sub).resolve() for sub in opts.module} if opts.module else found
    if not selected or not selected <= found:
        raise ValueError("Expected at least one discovered go.mod for the requested modules")
    for module in sorted(selected):
        check_module(root, module, opts.tags, opts.cross)
    print("Passed", len(selected), "module(s).",
          "Cross checks only. Target tests still required." if opts.cross else "Native job.")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError) as exc:
        sys.exit(f"Go checks failed. {exc}")
