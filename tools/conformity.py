# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Evaluate a scoped, revision-bound GDCS evidence packet using only the standard library."""

import base64
import csv
from datetime import date, datetime, timezone
import hashlib
import json
import math
from pathlib import Path
import re
import statistics
import subprocess
import tempfile

PHASES = ("startup", "steady", "burst", "recovery", "drain")
PEAKS = ("peakRSSBytes", "peakCgroupBytes", "peakExternalBytes")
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
    require(isinstance(value, str) and value.strip() == value and value and len(value.splitlines()) == 1,
            "Expected nonempty single-line string")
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


def parse(data):
    return json.loads(data, object_pairs_hook=unique,
                      parse_constant=lambda v: require(False, f"Invalid constant {v}"))


def load(path):
    return parse(path.read_bytes())


def digest(path):
    result = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1048576), b""):
            result.update(block)
    return result.hexdigest()


def integer(value, minimum=0):
    require(type(value) is int and value >= minimum, "Expected bounded integer")
    return value


def identity(name):
    require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._@-]{0,127}", string(name)), "Invalid account ID")
    return name


def policy(path):
    raw = path.read_bytes()
    doc = obj(parse(raw), ("reviewers", "runners", "owners"))
    require(strings(doc["owners"]), "Empty owner list")
    for owner in doc["owners"]:
        identity(owner)
    keys = set()
    for role in ("reviewers", "runners"):
        require(isinstance(doc[role], dict), "Invalid trust policy")
        for name, key in doc[role].items():
            identity(name)
            require(re.fullmatch(r"ssh-ed25519 [A-Za-z0-9+/]{68}", string(key)), "Expected Ed25519 public key")
            raw_key = base64.b64decode(key.split()[1], validate=True)
            require(raw_key.startswith(bytes.fromhex("0000000b") + b"ssh-ed25519" + bytes.fromhex("00000020")),
                    "Malformed Ed25519 key")
            require(raw_key not in keys, "Duplicate signing key")
            keys.add(raw_key)
    require(doc["reviewers"], "No trusted reviewer")
    return doc, hashlib.sha256(raw).hexdigest()


def manifest(path, extra, full):
    if path is None:
        path = Path(".gdcs.json")
        if not path.exists() and not full:
            return {"profiles": sorted(set(extra) | {"baseline"}), "modules": {}, "workloads": {}}
    original = digest(path)
    data = obj(load(path), ("version", "profiles", "modules", "targets", "exclusions"),
               ("adapters", "tuning", "workloads", "profileReasons", "requirements", "envelopes"))
    require(integer(data["version"]) == 4 or data["version"] == 3 and not full,
            "Use version 4 for conformity. Version 3 supports preliminary checks only.")
    profiles = set(strings(data["profiles"]))
    require("baseline" in profiles and profiles <= set(PROFILES), "Invalid profile list")
    if full:
        require(set(extra) <= profiles, "Record additional profiles in the reviewed manifest")
    profiles.update(extra)
    data["profiles"] = sorted(profiles)
    for name in ("modules", "exclusions", "workloads", "envelopes"):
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
    if data["version"] == 4:
        reasons = obj(data["profileReasons"], PROFILES)
        for reason in reasons.values():
            string(reason)
        require(strings(data["requirements"]), "Missing product requirements")
        if full:
            require(bool(data["workloads"]) == ("memory-sensitive" in profiles), "Missing workload budgets")
            require(bool(data.get("adapters")) == ("external-memory" in profiles), "Missing adapter scope")
        obj(data["envelopes"], data.get("adapters", []))
        for envelope in data["envelopes"].values():
            obj(envelope, ("quotaBytes", "peakRSSBytes", "peakCgroupBytes"))
            for value in envelope.values():
                integer(value, 1)
    for key, spec in data["workloads"].items():
        string(key)
        obj(spec, ("runner", "load", "limits"), ("median", "minSamples", "trials"))
        string(spec["runner"])
        string(spec["load"])
        obj(spec["limits"], ("peakRSSBytes", "peakCgroupBytes", "p99Ns", "minOpsPerSecond"), METRICS)
        for limit in spec["limits"].values():
            number(limit)
        if data["version"] == 4:
            identity(spec["runner"])
            integer(spec["minSamples"], 100)
            integer(spec["trials"], 10)
            require(set(strings(spec["median"])) <= spec["limits"].keys() - set(PEAKS),
                    "Unknown statistical metric or soft peak limit")
            require(spec["limits"]["minOpsPerSecond"] > 0, "Throughput must be positive")
            if data["envelopes"]:
                require("peakExternalBytes" in spec["limits"], "Missing external limit")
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
                require(code in ("MEM-11", "MEM-14", "API-07", "NUM-07"), "Unexpected analyzer diagnostic")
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


def contained(folder, relative):
    path = (folder / relative).resolve()
    require(not Path(relative).is_absolute() and path.is_relative_to(folder.resolve())
            and path.is_file(), "Missing or unsafe evidence path")
    return path


def artifact(folder, record):
    name = string(record["file"])
    data = contained(folder, name).read_bytes()
    require(data and hashlib.sha256(data).hexdigest() == record["sha256"], f"Missing or altered evidence {name}")
    return data


def snapshot(folder):
    packet = contained(folder, "evidence.json")
    before = digest(packet)
    contents = load(packet)
    for field in ("records", "workloads"):
        require(isinstance(contents[field], dict), f"Invalid {field}")
        for proof in contents[field].values():
            require(isinstance(proof, dict), "Invalid attachment record")
            artifact(folder, proof)
    require(before == digest(packet), "Packet changed during read")
    return before


def verify(folder, signature, payload, principal, trusted, namespace):
    require(identity(principal) in trusted, f"Untrusted {namespace} identity")
    sig = contained(folder, signature).read_bytes()
    with tempfile.TemporaryDirectory() as temp:
        allowed = Path(temp, "allowed")
        signed = Path(temp, "proof.sig")
        allowed.write_text(f"{principal} {trusted[principal]}\n", encoding="ascii")
        signed.write_bytes(sig)
        result = subprocess.run(["ssh-keygen", "-Y", "verify", "-f", allowed, "-I", principal,
                                 "-n", namespace, "-s", signed], input=payload,
                                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        require(result.returncode == 0, f"Invalid {namespace} signature for {principal}")


def trace(config, rows, records):
    obj(rows, config["requirements"])
    reverse = {}
    covered = set()
    for code, links in rows.items():
        require(isinstance(links, list) and links, f"Untraced requirement {code}")
        for link in links:
            obj(link, ("module", "symbol", "verification", "owner", "evidence"))
            module, symbol = string(link["module"]), string(link["symbol"])
            require(module in config["modules"], "Unknown trace component")
            string(link["verification"])
            evidence = records.get(string(link["evidence"]))
            require(evidence and evidence["owner"] == identity(link["owner"])
                    and evidence["decision"] in ("verified", "deviation"), "Missing trace evidence")
            reverse.setdefault(module, {}).setdefault(symbol, []).append(code)
            covered.add(module)
    require(covered == config["modules"].keys(), "Untraced module")
    return reverse


def ledger(envelopes, rows):
    obj(rows, envelopes)
    failed = set()
    for adapter, entry in rows.items():
        obj(entry, ("initialBytes", "reservedBytes", "releasedBytes", "peakBytes", "finalBytes",
                    "peakRSSBytes", "peakCgroupBytes", "openBorrows", "uncertainReleases"))
        for value in entry.values():
            integer(value)
        limits = envelopes[adapter]
        require(entry["peakRSSBytes"] and entry["peakCgroupBytes"] and entry["reservedBytes"]
                and max(entry["initialBytes"], entry["finalBytes"], 1) <= entry["peakBytes"]
                <= entry["initialBytes"] + entry["reservedBytes"], "Invalid adapter measurement")
        if (entry["openBorrows"] or entry["uncertainReleases"]
                or entry["initialBytes"] != entry["finalBytes"]
                or entry["reservedBytes"] != entry["releasedBytes"]):
            failed.add("MEM-12")
        if (entry["peakBytes"] > limits["quotaBytes"]
                or any(entry[k] > limits[k] for k in ("peakRSSBytes", "peakCgroupBytes"))):
            failed.add("MEM-13")
    return failed


def percentile(histogram, count):
    require(isinstance(histogram, list), "Missing latency histogram")
    upto = previous = -1
    seen = 0
    for pair in histogram:
        require(isinstance(pair, list) and len(pair) == 2, "Expected latency and count")
        upper, samples = integer(pair[0]), integer(pair[1], 1)
        require(upper > previous, "Latency bounds must increase")
        previous = upper
        seen += samples
        if upto < 0 and seen * 100 >= count * 99:
            upto = upper
    require(seen == count, "Incomplete latency histogram")
    return upto


def measure(phases, minimum):
    """Compute one launch's worst service phase and full-lifecycle high water marks."""
    obj(phases, PHASES)
    values = {k: 0 for k in METRICS}
    service = []
    for name in PHASES:
        p = phases[name]
        obj(p, ("durationNs", "operations", "errors", "timeouts", "latencyNs", "allocatedBytes",
                "allocations", "liveBytes", "scannableBytes", "gcCycles", "gcCPUSeconds",
                "runtimeBytes", "rssBytes", "cgroupBytes", *PEAKS))
        for k, v in p.items():
            if k == "gcCPUSeconds":
                number(v)
            elif k != "latencyNs":
                integer(v)
        require(p["durationNs"] and 0 < p["rssBytes"] <= p["peakRSSBytes"]
                and 0 < p["cgroupBytes"] <= p["peakCgroupBytes"], "Missing duration or peak")
        count = p["operations"]
        p99 = percentile(p["latencyNs"], count)
        if name in ("steady", "burst", "recovery"):
            require(count >= minimum, "Insufficient latency sample")
            service.append(count * 1e9 / p["durationNs"])
            values["p99Ns"] = max(values["p99Ns"], p99)
            values["allocsPerOp"] = max(values["allocsPerOp"], p["allocations"] / count)
            values["bytesPerOp"] = max(values["bytesPerOp"], p["allocatedBytes"] / count)
        for metric in (*PEAKS, "liveBytes", "scannableBytes"):
            values[metric] = max(values[metric], p[metric])
        for metric in ("gcCPUSeconds", "gcCycles"):
            values[metric] += p[metric]
        values["failedOps"] = values.get("failedOps", 0) + p["errors"] + p["timeouts"]
    values["minOpsPerSecond"] = min(service)
    for value in values.values():
        number(value)
    return values


def budget(name, spec, record, folder, context, trusted, envelopes):
    obj(record, ("runner", "file", "sha256"))
    require(record["runner"] == spec["runner"], "Unapproved runner")
    payload = artifact(folder, record)
    verify(folder, record["file"] + ".sig", payload, spec["runner"], trusted["runners"], "gdcs-workload")
    raw = obj(parse(payload), ("runner", "load", "workload", "trials", "context", "environment"))
    require(raw["runner"] == spec["runner"] and raw["load"] == spec["load"]
            and raw["workload"] == name and raw["context"] == context, "Mismatched workload evidence")
    for value in obj(raw["environment"], ("hardware", "runtime", "isolation", "sampling")).values():
        string(value)
    trials = raw["trials"]
    require(isinstance(trials, list) and len(trials) == spec["trials"], "Expected declared trial count")
    launches = {}
    starts = set()
    failed = set()
    for trial in trials:
        obj(trial, ("id", "job", "started", "input", "phases", "ledger"))
        string(trial["job"])
        start = datetime.fromisoformat(trial["started"].replace("Z", "+00:00"))
        require(start.tzinfo and start <= datetime.now(timezone.utc), "Missing timezone or future launch")
        require(re.fullmatch("[0-9a-f]{64}", string(trial["input"])), "Invalid workload input digest")
        key = string(trial["id"])
        require(key not in launches and (trial["job"], start) not in starts, "Duplicate launch ID or job start")
        starts.add((trial["job"], start))
        launches[key] = measure(trial["phases"], spec["minSamples"])
        failed.update(ledger(envelopes, trial["ledger"]))
        if trial["ledger"]:
            for row in trial["ledger"].values():
                require(all(row[k] == launches[key][k] for k in ("peakRSSBytes", "peakCgroupBytes")),
                        "Adapter process peak mismatch")
            peaks = [row["peakBytes"] for row in trial["ledger"].values()]
            require(max(peaks) <= launches[key]["peakExternalBytes"] <= sum(peaks), "External peak mismatch")
        else:
            require(not launches[key]["peakExternalBytes"], "Unscoped external memory")
    result = {}
    for metric, limit in spec["limits"].items():
        values = [t[metric] for t in launches.values()]
        lower = metric == "minOpsPerSecond"
        aggregate = statistics.median if metric in spec["median"] else min if lower else max
        value = number(aggregate(values))
        passed = value >= limit if lower else value <= limit
        result[metric] = {"observed": value, "limit": limit, "passed": passed, "aggregate": aggregate.__name__}
    if any(not x["passed"] for x in result.values()) or any(t["failedOps"] for t in launches.values()):
        failed.add("MEM-09")
    return {"limits": result, "launches": launches, "findings": sorted(failed)}


def evaluate(config, context, folder, out, trust, expected):
    from security import build_report
    register = load(ROOT / "docs/directives.json")
    data = contained(folder, "evidence.json").read_bytes()
    require(hashlib.sha256(data).hexdigest() == expected, "Changed evidence packet")
    packet = obj(parse(data), ("version", "context", "records", "workloads", "ledger", "trace"), ("controls",))
    require(integer(packet["version"]) == 4 and packet["context"] == context, "Evidence context differs from run")
    active = {d["id"]: d for d in register["directives"] if set(d["profiles"]) & set(config["profiles"])}
    records = packet["records"]
    require(isinstance(records, dict) and records.keys() <= active.keys(), "Evidence outside scope")
    result = {"context": context, "packet": expected, "decisions": {}, "workloads": {}}
    require(isinstance(packet.get("controls", {}), dict), "Invalid controls")
    gaps = build_report(config["profiles"], packet.get("controls", {}), context=context)
    save(out / "security-gaps.json", gaps)
    today = datetime.now(timezone.utc).date()
    verified = set()
    for code, directive in active.items():
        if code not in records:
            status = "advisory" if directive["level"] == "Advisory" else "missing"
        else:
            review = obj(records[code], ("decision", "reviewer", "owner", "date", "expires", "file",
                                         "sha256", "reason"), ("deviation",))
            status = review["decision"]
            require(status in ("verified", "inapplicable", "deviation", "failed"), "Invalid decision")
            reviewer = identity(review["reviewer"])
            require(reviewer.casefold() != identity(review["owner"]).casefold()
                    and review["owner"] in trust["owners"], f"Unknown owner or self-review for {code}")
            if reviewer not in verified:
                verify(folder, f"approval-{reviewer}.sig", data, reviewer, trust["reviewers"], "gdcs-review")
                verified.add(reviewer)
            require(date.fromisoformat(review["date"]) <= today < date.fromisoformat(review["expires"]),
                    f"Stale or future review {code}")
            string(review["reason"])
            artifact(folder, review)
            if code in config["exclusions"] or status == "inapplicable":
                require(status == "inapplicable" and config["exclusions"].get(code) == review["reason"]
                        and code not in {"GOV-01", "GOV-02", "GOV-04", "GOV-05", "GOV-09", "TST-01", "DEP-01",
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
    failed = {code for code, status in result["decisions"].items()
              if status == "failed" and active[code]["level"] != "Advisory"}
    failed.update(ledger(config["envelopes"], packet["ledger"]))
    obj(packet["workloads"], config["workloads"])
    for name, spec in config["workloads"].items():
        measured = budget(name, spec, packet["workloads"][name], folder, context, trust, config["envelopes"])
        result["workloads"][name] = measured
        failed.update(measured["findings"])
    try:
        result["reverseTrace"] = trace(config, packet["trace"], records)
    except (ValueError, TypeError, KeyError) as exc:
        if not failed:
            raise
        result["traceError"] = str(exc)
    missing = [code for code, status in result["decisions"].items() if status == "missing"]
    result["findings"] = sorted(failed)
    result["missing"] = missing
    result["status"] = "findings" if failed else "incomplete" if missing else "passed"
    save(out / "conformity.json", result)
    with (out / "decisions.csv").open("w", newline="") as stream:
        writer = csv.writer(stream)
        writer.writerow(("directive", "decision"))
        writer.writerows(result["decisions"].items())
    require(failed or not missing, f"Missing evidence for {len(missing)} directives")
    return sorted(failed)
