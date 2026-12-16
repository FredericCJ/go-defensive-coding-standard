#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Check a Git tree and its Go modules. Python 3.10+, standard library."""
import argparse
from collections import defaultdict
from datetime import datetime, timezone
import json
from pathlib import Path
import os
import re
import shutil
import subprocess
import sys
import tempfile

from diagnostics import enrich
import conformity

PINS = json.loads(Path(__file__).with_name("toolchain.json").read_text())
LINT = PINS["golangci-lint"]
META = {"go.mod", "go.work", "go.sum", "go.work.sum"}


class Finding(Exception):
    """A confirmed diagnostic, distinct from a broken tool or incomplete scan."""

    def __init__(self, message, ids):
        super().__init__(message)
        self.ids = sorted(set(ids))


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
        yield "SRC-01 byte order mark"
    try:
        data.decode("utf-8")
    except UnicodeDecodeError:
        yield "SRC-01 invalid UTF-8"
    if b"\r" in data or b"\x00" in data:
        yield "SRC-01 CR or NUL byte"
    if data and (not data.endswith(b"\n") or data.endswith(b"\n\n")):
        yield "SRC-02 expected one final LF"
    if not data and not name.endswith(".sum"):
        yield "SRC-02 empty source or manifest"


def language_version(module, compiler):
    manifest = json.loads(command("go", "mod", "edit", "-json", module / "go.mod",
                                  cwd=module, capture=True))
    language = manifest.get("Go") or "1.16"  # implicit default in modules
    parsed = re.fullmatch(r"1\.(\d+)(?:\.\d+|(?:beta|rc)\d+)?", language)
    if not parsed or int(parsed[1]) > int(compiler.split(".")[1]):
        raise ValueError(f"Unsupported Go language {language} in {module}")
    return PINS["go"][0] if int(parsed[1]) <= 26 else compiler


def binary(name, root, *, version=None, module=None):
    path = shutil.which(name)
    if not path:
        raise ValueError(f"Missing {name}")
    info = command("go", "version", "-m", path, cwd=root, capture=True).decode()
    if version and info.splitlines()[0].split()[-1] != "go" + version:
        raise ValueError(f"Expected {name} built with go{version}")
    if module:
        tool, package = module
        expected = ["mod", package, PINS[tool], PINS[tool + "-module-sum"]]
        if not any(line.split() == expected for line in info.splitlines()):
            raise ValueError(f"Expected {name} from {package}@{PINS[tool]}")
    return path


def check_format(executable, files, folder, directive):
    # Both tools can exit successfully even when -l lists changes.
    for start in range(0, len(files), 32):
        changed = command(executable, "-l", *files[start:start + 32],
                          cwd=folder, capture=True)
        if changed:
            raise Finding(f"Run {Path(executable).name} on\n" + os.fsdecode(changed), [directive])


def generated(path):
    for line in path.read_bytes().splitlines():
        if re.fullmatch(rb"// Code generated .* DO NOT EDIT\.", line):
            return True
        if re.match(rb"\s*package\s", line):
            break
    return False


def layout(root, paths, compiler):
    bad = []
    gofiles = []
    for path in paths:
        raw = path.read_bytes()
        errors = list(text_errors(raw, path.name))
        if errors:
            bad.extend((f"{path.relative_to(root)} — {error}", error.split()[0])
                       for error in errors)
            continue
        if path.name.endswith(".go"):
            gofiles.append(path)
        elif path.name in ("go.mod", "go.work"):
            kind = path.suffix[1:]
            formatted = command("go", kind, "edit", "-print", path,
                                cwd=path.parent, capture=True)
            if formatted != raw:
                bad.append((f"{path.relative_to(root)} — IMP-05 run go {kind} edit -fmt", "IMP-05"))
    if bad:
        raise Finding("\n".join(item[0] for item in bad), [item[1] for item in bad])
    modules = {path.parent: language_version(path.parent, compiler)
               for path in paths if path.name == "go.mod"}
    grouped = defaultdict(list)
    for path in gofiles:
        owner = next((p for p in path.parents if p in modules), None)
        grouped[owner].append(path)
    goroot = os.fsdecode(command("go", "env", "GOROOT", cwd=root, capture=True)).strip()
    for module, files in grouped.items():
        version = modules.get(module, compiler)
        formatter = (str(Path(goroot) / "bin" / "gofmt") if version == compiler
                     else "gofmt" + version.rsplit(".", 1)[0])
        print(f"{module or root}: gofmt {version}", flush=True)
        check_format(binary(formatter, root, version=version), files, module or root, "FMT-01")
    print(f"Layout passed for {len(paths)} files, including {len(gofiles)} Go sources.")
    return {m: (version, grouped[m]) for m, version in modules.items()}


def tool_versions(root, full):
    version = command("go", "env", "GOVERSION", cwd=root, capture=True).decode().strip()
    if version not in ["go" + pin for pin in PINS["go"]]:
        raise ValueError(f"Unapproved Go toolchain {version}")
    print(version)
    if full:
        linter = command("golangci-lint", "version", cwd=root, capture=True).decode()
        if not re.search(r"\bversion v?" + re.escape(LINT) + r"(?:\s|$)", linter):
            raise ValueError(f"Expected golangci-lint {LINT}, found {linter}")
        binary("govulncheck", root, module=("govulncheck", "golang.org/x/vuln"))
        analyzer = binary("gdcscheck", root, version=PINS["go"][-1])
        modules = command("go", "version", "-m", analyzer, cwd=root, capture=True).decode()
        if not any(line.split() == ["dep", "golang.org/x/tools", PINS["goimports"],
                                     PINS["goimports-module-sum"]] for line in modules.splitlines()):
            raise ValueError("Unapproved gdcscheck dependencies")
        print(linter.strip(), "govulncheck", PINS["govulncheck"])
    return version.removeprefix("go")


def snapshot(module):
    return {n: (module / n).read_bytes() if (module / n).exists() else None
            for n in ("go.mod", "go.sum")}


def check_module(root, module, opts, version, files, report):
    tags = opts.tags
    conf = root / ".golangci.yml"
    def run(*args):
        command(*args, cwd=module)
    flags = [f"-tags={tags}"] if tags else []
    lint_tags = [f"--build-tags={tags}"] if tags else []
    before = snapshot(module)
    run("go", "env", "GOOS", "GOARCH", "CGO_ENABLED")
    try:
        print("+", module, "go mod tidy -diff", flush=True)
        command("go", "mod", "tidy", "-diff", cwd=module, capture=True)
    except subprocess.CalledProcessError as exc:
        if exc.returncode == 1 and exc.stdout.startswith(b"diff current/"):
            print(os.fsdecode(exc.stdout))
            raise Finding("Module tidy diff", ["IMP-05", "DEP-02"]) from exc
        raise
    run("go", "mod", "verify")
    run("golangci-lint", "config", "verify", "-c", conf)
    imports = binary("goimports" + version.rsplit(".", 1)[0], module,
                     version=version, module=("goimports", "golang.org/x/tools"))
    check_format(imports, [p for p in files if not generated(p)], module, "IMP-03")
    with tempfile.TemporaryDirectory() as scratch:
        prefix = report or Path(scratch) / "lint"
        output = [f"--output.json.path={prefix}.json",
                  f"--output.sarif.path={prefix}.sarif", "--output.text.path=stdout"]
        try:
            run("golangci-lint", "run", "-c", conf, *lint_tags, *output, "./...")
        except subprocess.CalledProcessError as exc:
            if exc.returncode == 1:
                ids = enrich(prefix)
                if ids:
                    raise Finding("Analyzer findings in " + str(module), ids) from exc
            raise
        if enrich(prefix):
            raise ValueError("Lint reported findings but returned success")
    boundary = report.with_name(report.name.replace("lint-", "boundary-")) if report else None
    ids = conformity.boundary(module, opts.config, flags, boundary)
    if ids:
        raise Finding("Typed Go findings", ids)
    run("go", "build", "-mod=readonly", *flags, "-o", os.devnull, "./...")
    if not opts.cross:
        run("go", "test", "-count=1", "-mod=readonly", *flags, "./...")
        run("go", "test", "-race", "-count=1", "-mod=readonly", *flags, "./...")
    # JSON and SARIF scanner modes exit zero even on reachable findings.
    try:
        run("govulncheck", "-show", "version", "-db",
            os.environ.get("GOVULNDB", "https://vuln.go.dev"), "-test", *flags, "./...")
    except subprocess.CalledProcessError as exc:
        if exc.returncode == 3:
            raise Finding("Reachable vulnerability", ["DEP-05"]) from exc
        raise
    if snapshot(module) != before:
        raise ValueError(f"Module metadata changed in {module}")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--module", action="append", help="relative path, repeatable")
    p.add_argument("--tags", default="", help="comma-separated build tags")
    p.add_argument("--report-dir", type=Path, help="write run summary and lint JSON/SARIF")
    p.add_argument("--manifest", type=Path, help="project manifest (default .gdcs.json when present)")
    p.add_argument("--profile", action="append", default=[], choices=conformity.PROFILES)
    p.add_argument("--conformity", action="store_true", help="require complete native assessment")
    p.add_argument("--evidence-dir", type=Path, help="reviewed packet and hashed attachments")
    p.add_argument("--trust-policy", type=Path, help="independently managed reviewer and runner keys")
    p.add_argument("--subject", type=Path, help="built binary or assessed release artifact")
    jobs = p.add_mutually_exclusive_group()
    jobs.add_argument("--layout", action="store_true", help="file checks only")
    jobs.add_argument("--cross", action="store_true", help="skip execution of tests")
    opts = p.parse_args()
    if opts.layout and (opts.module or opts.tags):
        p.error("layout always covers the complete Git tree")
    if opts.conformity and (opts.layout or opts.cross or opts.module or not opts.report_dir or not opts.evidence_dir):
        p.error("--conformity needs a full native run, --report-dir and --evidence-dir")
    if opts.conformity and not (opts.trust_policy and opts.subject):
        p.error("--conformity needs --trust-policy and --subject")
    if (opts.evidence_dir or opts.trust_policy or opts.subject) and not opts.conformity:
        p.error("assessment inputs require --conformity")
    summary = {"assessment": "conformity" if opts.conformity else "checks", "status": "incomplete", "modules": [], "tags": opts.tags,
               "mode": "layout" if opts.layout else "cross" if opts.cross else "native",
               "started": datetime.now(timezone.utc).isoformat()}
    if opts.report_dir:
        opts.report_dir = opts.report_dir.resolve()
        opts.report_dir.mkdir(parents=True, exist_ok=True)
        if any(opts.report_dir.iterdir()):
            p.error("--report-dir must be empty")
    try:
        check(opts, summary)
        summary["status"] = "passed"
    except Finding as exc:
        summary.update(status="findings", directiveIds=exc.ids)
        if summary["modules"] and summary["modules"][-1]["status"] == "incomplete":
            summary["modules"][-1]["status"] = "findings"
        sys.exit(f"Go findings {', '.join(exc.ids)}: {exc}")
    finally:
        if opts.report_dir:
            summary["finished"] = datetime.now(timezone.utc).isoformat()
            (opts.report_dir / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")


def target(root):
    return "/".join(command("go", "env", "GOOS", "GOARCH", cwd=root, capture=True).decode().split())


def release_context(root, opts, summary):
    if command("git", "status", "--porcelain", "--untracked-files=all", cwd=root, capture=True):
        raise ValueError("Conformity requires a clean committed checkout and external output")
    ignored = command("git", "ls-files", "-z", "--others", "--ignored", "--exclude-standard",
                      "--", "*.go", "go.mod", "go.sum", "go.work", "go.work.sum", "**/go.mod",
                      "**/go.sum", "**/go.work", "**/go.work.sum", cwd=root, capture=True)
    if ignored:
        raise ValueError("Ignored Go inputs require a clean release checkout")
    if conformity.digest(opts.config["filename"]) != opts.config["sha256"]:
        raise ValueError("Changed manifest")
    register = conformity.load(conformity.ROOT / "docs/directives.json")
    if not opts.subject.is_file() or not opts.subject.stat().st_size:
        raise ValueError("Expected a nonempty release subject")
    opts.trust, policy_digest = conformity.policy(opts.trust_policy)
    return {"revision": command("git", "rev-parse", "HEAD", cwd=root, capture=True).decode().strip(),
            "manifest": opts.config["sha256"], "standard": register["version"],
            "go": summary["go"], "target": target(root), "tags": opts.tags,
            "modules": opts.config["modules"], "policy": policy_digest,
            "subject": conformity.digest(opts.subject),
            "tools": {tool: conformity.digest(Path(shutil.which(tool)))
                      for tool in ("go", "gdcscheck", "golangci-lint", "govulncheck")},
            "inputs": {path: conformity.digest(conformity.ROOT / path)
                       for path in ("tools/toolchain.json", "tools/check-go.py", "tools/conformity.py",
                                    "tools/security.py", "tools/diagnostics.py", "docs/directives.json",
                                    "standard/controls.json", ".golangci.yml")},
            "cgo": command("go", "env", "CGO_ENABLED", cwd=root, capture=True).decode().strip()}


def check(opts, summary):
    root = Path.cwd().resolve()
    top = command("git", "rev-parse", "--show-toplevel", cwd=root, capture=True)
    if Path(os.fsdecode(top).strip()).resolve() != root:
        raise ValueError("run at the Git repository root")
    os.environ.update(GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="", GO111MODULE="on")
    head = subprocess.run(["git", "rev-parse", "--verify", "--quiet", "HEAD"], cwd=root,
                          stdout=subprocess.PIPE, text=True, check=False)
    summary["revision"] = head.stdout.strip() if head.returncode == 0 else None
    opts.config = conformity.manifest(opts.manifest, opts.profile, opts.conformity)
    summary["profiles"] = opts.config["profiles"]
    paths = list(sources(root))
    if not paths:
        raise ValueError("No Go inputs found")
    summary["go"] = tool_versions(root, not opts.layout)
    modules = layout(root, paths, summary["go"])
    config = opts.config
    if "sha256" in config:
        scope = {}
        for mod in modules:
            spec = json.loads(command("go", "mod", "edit", "-json", cwd=mod, capture=True))
            scope[str(mod.relative_to(root))] = spec.get("Go") or "1.16"
        if scope != config["modules"]:
            raise ValueError(f"Module or language scope differs from manifest: {scope}")
        if target(root) not in config["targets"]:
            raise ValueError("Active target missing from manifest")
    if opts.report_dir and not opts.conformity and ("sha256" in config or opts.profile):
        from security import build_report
        scope = {"revision": summary["revision"], "manifest": config.get("sha256"),
                 "target": target(root), "go": summary["go"], "tags": opts.tags}
        conformity.save(opts.report_dir / "security-gaps.json", build_report(config["profiles"], context=scope))
    if opts.layout:
        return
    if opts.conformity:
        for path in (opts.trust_policy, opts.subject, opts.evidence_dir, opts.report_dir):
            if path.resolve().is_relative_to(root):
                raise ValueError("Assessment inputs and results must be outside the checkout")
        if any(path.resolve().is_relative_to(opts.evidence_dir.resolve())
               for path in (opts.trust_policy, opts.subject, opts.report_dir)):
            raise ValueError("Keep policy, subject and results outside evidence")
        context = release_context(root, opts, summary)
        summary.update(revision=context["revision"], context=context)
        conformity.save(opts.report_dir / "context.json", context)
        packet_hash = conformity.snapshot(opts.evidence_dir)
    found = set(modules)
    selected = {(root / sub).resolve() for sub in opts.module} if opts.module else found
    if not selected or not selected <= found:
        raise ValueError("Expected at least one discovered go.mod for the requested modules")
    for index, module in enumerate(sorted(selected)):
        name = f"lint-{index}"
        row = {"module": str(module.relative_to(root)), "report": name, "status": "incomplete"}
        summary["modules"].append(row)
        check_module(root, module, opts, *modules[module],
                     opts.report_dir / name if opts.report_dir else None)
        row["status"] = "passed"
    if opts.conformity:
        if (context != release_context(root, opts, summary)
                or packet_hash != conformity.snapshot(opts.evidence_dir)):
            raise ValueError("Changed release inputs")
        summary["packet"] = packet_hash
        failed = conformity.evaluate(config, context, opts.evidence_dir, opts.report_dir,
                                     opts.trust, packet_hash)
        if failed:
            raise Finding("Evidence or workload budget failed", failed)
    print("Passed", len(selected), "module(s).",
          "Cross checks only. Target tests still required." if opts.cross else "Native job.")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, TypeError, OverflowError, KeyError, OSError, subprocess.CalledProcessError) as exc:
        print(f"Go checks incomplete. {exc}", file=sys.stderr)
        sys.exit(2)
