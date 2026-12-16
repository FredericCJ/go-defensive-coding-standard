# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Evaluate a scoped, revision-bound GDCS evidence packet using only the standard library."""

import csv
from datetime import date, datetime, timezone
import hashlib
import json
import math
from pathlib import Path
import re
import statistics
import subprocess

ROOT = Path(__file__).resolve().parents[1]
PROFILES = ("baseline", "service", "open-source", "distribution", "memory-sensitive", "external-memory")
METRICS = ("peakRSSBytes", "peakCgroupBytes", "p99Ns", "allocsPerOp", "bytesPerOp", "minOpsPerSecond",
           "peakExternalBytes", "liveBytes", "scannableBytes", "gcCPUSeconds", "gcCycles")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def obj(value, required, optional=()):
    require(isinstance(value, dict) and set(required) <= value.keys()
            and value.keys() <= set(required) | set(optional), f"Expected fields {required} and optional {optional}")
    return value


def string(value):
    require(isinstance(value, str) and value.strip() == value and value, "Expected nonempty string")
    return value


def strings(values):
    require(isinstance(values, list) and all(string(v) for v in values)
            and len(values) == len(set(values)), "Expected unique strings")
    return values


def number(value):
    require(type(value) in (float, int) and value >= 0 and math.isfinite(value), "Invalid measurement")
    return value


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs), "Duplicate JSON field")
    return result


def load(path):
    return json.loads(path.read_bytes(), object_pairs_hook=unique,
                      parse_constant=lambda v: require(False, f"Invalid constant {v}"))


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def manifest(path, extra, full):
    if path is None:
        path = Path(".gdcs.json")
        if not path.exists() and not full:
            return {"profiles": sorted(set(extra) | {"baseline"}), "modules": {}, "workloads": {}}
    original = digest(path)
    data = obj(load(path), ("version", "profiles", "modules", "targets", "exclusions"),
               ("adapters", "tuning", "workloads"))
    require(data["version"] == 3 and type(data["version"]) is int, "Expected manifest version 3")
    profiles = set(strings(data["profiles"]))
    require("baseline" in profiles and profiles <= set(PROFILES), "Invalid profile list")
    if full:
        require(set(extra) <= profiles, "Record additional profiles in the reviewed manifest")
    profiles.update(extra)
    data["profiles"] = sorted(profiles)
    for name in ("modules", "exclusions", "workloads"):
        require(isinstance(data.setdefault(name, {}), dict), f"Expected {name} object")
    require(data["modules"] and strings(data["targets"]), "Missing scope")
    for target in data["targets"]:
        require(re.fullmatch(r'[a-z0-9]+/[a-z0-9]+', target), "Invalid target")
    for module, language in data["modules"].items():
        require(string(module) and re.fullmatch(r"1\.\d+(?:\.\d+)?", string(language)), "Invalid module")
    for key in ("adapters", "tuning"):
        for pkg in strings(data.get(key, [])):
            require(re.fullmatch(r'[a-zA-Z0-9_.~+/-]+', pkg) and '...' not in pkg, "Use exact import paths")
    require(not data.get("adapters") or "external-memory" in profiles, "Adapter requires external-memory")
    register = load(ROOT / "docs/directives.json")
    ids = {d["id"] for d in register["directives"] if profiles.intersection(d["profiles"])}
    for code, reason in data["exclusions"].items():
        require(code in ids and string(reason), "Unknown exclusion")
    require(not data["workloads"] or "memory-sensitive" in profiles, "Workloads require memory-sensitive")
    for key, spec in data["workloads"].items():
        string(key)
        obj(spec, ("runner", "load", "limits"))
        string(spec["runner"])
        string(spec["load"])
        obj(spec["limits"], ("peakRSSBytes", "peakCgroupBytes", "p99Ns", "minOpsPerSecond"), METRICS)
        for limit in spec["limits"].values():
            number(limit)
    data["sha256"] = digest(path)
    require(original == data["sha256"], "Manifest changed during read")
    data["filename"] = path.resolve()
    return data


def boundary(module, config, tags, prefix):
    args = ["gdcscheck", "-json", "-adapters=" + ",".join(config.get("adapters", [])),
            "-tuning=" + ",".join(config.get("tuning", [])), "./..."]
    import os
    run = subprocess.run(args, cwd=module, check=True, stdout=subprocess.PIPE,
                         env={**os.environ, "GOFLAGS": " ".join(["-mod=readonly"] + tags)})
    report = json.loads(run.stdout)
    results = []
    for package, checks in report.items():
        for name, entries in checks.items():
            require(name == "gdcsboundary" and isinstance(entries, list), "Boundary analysis incomplete")
            for entry in entries:
                code, _, _ = entry["message"].partition(" ")
                require(code in ("MEM-11", "MEM-14"), "Unexpected analyzer diagnostic")
                path, line, col = entry["posn"].rsplit(":", 2)
                loc = {"artifactLocation": {"uri": Path(path).as_uri()},
                       "region": {"startLine": int(line), "startColumn": int(col)}}
                results.append({"ruleId": code, "message": {"text": entry["message"]},
                                "locations": [{"physicalLocation": loc}]})
                print(package, entry["posn"], entry["message"])
    if prefix:
        output = {"version": "2.1.0", "runs": [{"tool": {"driver": {"name": "gdcscheck"}},
                                                 "results": results}]}
        save(prefix.with_suffix(".json"), report)
        save(prefix.with_suffix(".sarif"), output)
    return sorted({r["ruleId"] for r in results})


def save(path, data):
    path.write_text(json.dumps(data, indent=2, allow_nan=False) + "\n")


def artifact(folder, record):
    name = Path(string(record["file"]))
    file = (folder / name).resolve()
    require(not name.is_absolute() and file.is_relative_to(folder.resolve()) and file.is_file()
            and digest(file) == record["sha256"], f"Missing or altered evidence {name}")


def snapshot(folder):
    packet = folder / "evidence.json"
    before = digest(packet)
    contents = load(packet)
    for field in ("records", "workloads"):
        require(isinstance(contents[field], dict), f"Invalid {field}")
        for proof in contents[field].values():
            require(isinstance(proof, dict), "Invalid attachment record")
            artifact(folder, proof)
    require(before == digest(packet), "Packet changed during read")
    return before


def budget(name, spec, record, folder, context):
    obj(record, ("runner", "controlled", "trials", "file", "sha256"))
    require(record["controlled"] is True and record["runner"] == spec["runner"], "Unapproved runner")
    artifact(folder, record)
    # Reconcile measurements with their original workload and release context.
    raw = load(folder / record["file"])
    obj(raw, ("runner", "load", "workload", "trials", "context"))
    require(raw["runner"] == spec["runner"] and raw["load"] == spec["load"]
            and raw["workload"] == name and raw["context"] == context
            and raw["trials"] == record["trials"], "Mismatched workload evidence")
    trials = raw["trials"]
    require(isinstance(trials, list) and len(trials) >= 10, "At least ten independent trials required")
    for trial in trials:
        obj(trial, spec["limits"], METRICS)
        for v in trial.values():
            number(v)
    result = {}
    for name, limit in spec["limits"].items():
        values = [t[name] for t in trials]
        value = max(values) if name.startswith("peak") else statistics.median(values)
        ok = value >= limit if name == "minOpsPerSecond" else value <= limit
        result[name] = {"observed": value, "limit": limit, "passed": ok}
    return result


def evaluate(config, context, folder, out):
    from security import build_report
    register = load(ROOT / "docs/directives.json")
    packet = load(folder / "evidence.json")
    obj(packet, ("context", "records", "workloads"), ("controls",))
    require(packet["context"] == context, "Evidence context differs from this run")
    active = {d["id"]: d for d in register["directives"] if set(d["profiles"]) & set(config["profiles"])}
    records = packet["records"]
    require(isinstance(records, dict) and records.keys() <= active.keys(), "Evidence outside scope")
    result = {"context": context, "decisions": {}, "workloads": {}}
    require(isinstance(packet.get("controls", {}), dict), "Invalid controls")
    gaps = build_report(config["profiles"], packet.get("controls", {}))
    save(out / "security-gaps.json", gaps)
    today = datetime.now(timezone.utc).date()
    for code, directive in active.items():
        review = records.get(code)
        if review is None:
            status = "advisory" if directive["level"] == "Advisory" else "missing"
        else:
            obj(review, ("decision", "reviewer", "owner", "date", "expires", "file", "sha256", "reason"),
                ("deviation",))
            status = review["decision"]
            require(status in ("verified", "inapplicable", "deviation", "failed"), "Invalid decision")
            require(string(review["owner"]).casefold() != string(review["reviewer"]).casefold(),
                    f"Independent reviewer required for {code}")
            require(date.fromisoformat(review["date"]) <= today < date.fromisoformat(review["expires"]),
                    f"Stale or future review {code}")
            string(review["reason"])
            artifact(folder, review)
            if code in config["exclusions"] or status == "inapplicable":
                require(status == "inapplicable" and config["exclusions"].get(code) == review["reason"]
                        and code not in {"GOV-01", "GOV-02", "GOV-04", "GOV-05", "TST-01", "DEP-01",
                                         "MEM-09", "MEM-10", "MEM-11", "MEM-12", "MEM-13"},
                        f"Invalid applicability decision for {code}")
            if status == "deviation":
                require(directive["deviations"] == "approval-required", f"Waiver prohibited for {code}")
                dev = obj(review["deviation"], ("id", "risk", "scope", "alternatives", "compensation"))
                require(re.fullmatch(r"DEV-[0-9]+", string(dev["id"])) and all(string(v) for v in dev.values()),
                        "Invalid deviation")
            elif "deviation" in review:
                raise ValueError(f"Unexpected deviation for {code}")
        result["decisions"][code] = status
    if "memory-sensitive" in config["profiles"]:
        require(config["workloads"], "Missing workload budgets")
    obj(packet["workloads"], config["workloads"])
    for name, spec in config["workloads"].items():
        result["workloads"][name] = budget(name, spec, packet["workloads"][name], folder, context)
    failed = [code for code, status in result["decisions"].items()
              if status == "failed" and active[code]["level"] != "Advisory"]
    if any(not row["passed"] for work in result["workloads"].values() for row in work.values()):
        failed.append("MEM-09")
    missing = [code for code, status in result["decisions"].items() if status == "missing"]
    result["status"] = "findings" if failed else "incomplete" if missing else "passed"
    save(out / "conformity.json", result)
    with (out / "decisions.csv").open("w", newline="") as stream:
        writer = csv.writer(stream)
        writer.writerow(("directive", "decision"))
        writer.writerows(result["decisions"].items())
    require(failed or not missing, f"Missing evidence for {len(missing)} directives")
    return failed
