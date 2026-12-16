# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B33. Exercise a bounded worker continuously under automatic GC on Linux amd64."""
import argparse
import copy
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import platform
import re
from statistics import median
import sys
import tempfile
import uuid

from memory import BASE, IMAGES, MIB, ROOT, cpus, execute, require

sys.path.insert(0, str(ROOT / "tools"))
import conformity


SOURCE = ROOT / "tests/memory/continuous"
BUILD = """
set -eu
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 ./...
go build -trimpath -o /out/worker .
"""
# Count, bytes per frame and maximum outstanding requests. Each launch starts cold.
SHAPE = {"startup": [32, 4096, 8], "steady": [4096, 4096, 8], "burst": [4096, 32768, 32],
         "recovery": [4096, 4096, 8], "drain": [32, 4096, 32]}
LIMITS = {"peakRSSBytes": 224*MIB, "peakCgroupBytes": 224*MIB, "p99Ns": 25_000_000,
          "minOpsPerSecond": 500}
TRIALS = 10


def sha(data):
    return hashlib.sha256(data).hexdigest()


def sources():
    paths = [Path(__file__).resolve(), ROOT / "ci/memory.py", SOURCE / "go.mod",
             *sorted(SOURCE.glob("*.go"))]
    return {str(p.relative_to(ROOT)): sha(p.read_bytes()) for p in paths}


def inputs():
    digest = hashlib.sha256()
    for name, (count, width, depth) in SHAPE.items():
        digest.update(f"{name}/{count}/{width}/{depth}\n".encode())
        digest.update(bytes(range(256)) * (width // 256))
    return digest.hexdigest()


def digest(record):
    return sha(json.dumps(record, sort_keys=True, allow_nan=False, separators=(",", ":")).encode())


def verify(data, version, count):
    require(data["source"] == sources(), "B33 source mismatch")
    require(data["version"] == version and data["image"] == IMAGES[version], "B33 build mismatch")
    require(data["tests"].startswith("ok") and re.fullmatch("[0-9a-f]{64}", data["binary"]), "B33 binary")
    require(data["target"] == "linux/amd64" and data["cpu"] and data["kernel"] and data["docker"], "B33 host")
    require(data["shape"] == SHAPE and data["limits"] == LIMITS and len(data["runs"]) == count, "B33 protocol")
    require(data["sampling"] == "phase boundaries through worker close" and data["exclusive"] is False,
            "B33 calibration scope")
    ids = set()
    jobs = set()
    summaries = []
    expected = inputs()
    for run in data["runs"]:
        trial = run["trial"]
        require(run["digest"] == digest({k: v for k, v in run.items() if k != "digest"}), "B33 log mismatch")
        require(run["binary"] == data["binary"] and trial["input"] == expected, "B33 trial context")
        require(trial["id"] not in ids and re.fullmatch("[0-9a-f]{32}", trial["id"]), "B33 repeated ID")
        require(trial["job"] not in jobs and re.fullmatch("[0-9a-f]{64}", trial["job"]), "B33 repeated container")
        started, finished = (datetime.fromisoformat(s) for s in (trial["started"], run["finished"]))
        require(started.tzinfo and finished.tzinfo and started < finished, "B33 timing")
        ids.add(trial["id"])
        jobs.add(trial["job"])
        require(run["go"] == "go" + version and run["procs"] == 2 and run["gc"] == "100"
                and run["limit"] == "160MiB", "B33 runtime")
        cg = run["cgroup"]
        require(cg["cpuset.cpus.effective"] == data["cpus"] and cg["cpu.max"] == "200000 100000"
                and cg["memory.max"] == str(256*MIB) and cg["memory.swap.max"] == "0", "B33 container limits")
        events = dict(line.split() for line in cg["memory.events"].splitlines())
        require(all(events[k] == "0" for k in ("max", "oom", "oom_kill")), "B33 pressure")
        values = conformity.measure(trial["phases"], 4096)
        require(not values["failedOps"] and not values["peakExternalBytes"] and trial["ledger"] == {},
                "B33 responses or ledger")
        require(values["gcCycles"] > 0 and values["liveBytes"] > 0, "B33 expected natural collection")
        previous = 0
        for name, (ops, size, _) in SHAPE.items():
            p = trial["phases"][name]
            require(p["operations"] == ops and p["allocations"] >= ops and p["allocatedBytes"] >= ops*size,
                    "B33 request accounting")
            require(p["runtimeBytes"] and p["scannableBytes"] and p["peakCgroupBytes"] >= previous,
                    "B33 missing runtime or cumulative peak")
            previous = p["peakCgroupBytes"]
        for metric, limit in LIMITS.items():
            ok = values[metric] >= limit if metric == "minOpsPerSecond" else values[metric] <= limit
            require(ok, f"B33 {trial['id']} missed {metric} with {values[metric]}")
        summaries.append(values)
    return summaries


def negative_controls(data, version):
    """Corrupt one record at a time and refresh its digest to test semantic checks."""
    first = data["runs"][0]
    for case, reason in (
        ("replay", "B33 repeated container"), ("duplicate", "B33 repeated ID"),
        ("subject", "B33 trial context"), ("peak", "Missing duration or peak"),
        ("missed", "missed p99Ns"), ("slow", "missed minOpsPerSecond"),
        ("incomplete", "Expected fields"), ("tampered", "B33 log mismatch"),
    ):
        changed = copy.deepcopy(data)
        run = changed["runs"][1]
        trial = run["trial"]
        phases = trial["phases"]
        if case == "replay":
            trial["job"] = first["trial"]["job"]
        elif case == "duplicate":
            trial["id"] = first["trial"]["id"]
        elif case == "subject":
            run["binary"] = "0"*64
        elif case == "peak":
            phases["drain"]["peakRSSBytes"] = 0
        elif case == "missed":
            phases["burst"]["latencyNs"] = [[1 << 25, 4096]]
            phases["burst"]["durationNs"] = 6_000_000_000
        elif case == "slow":
            phases["steady"]["durationNs"] = 10_000_000_000
        elif case == "incomplete":
            del phases["recovery"]
        elif case == "tampered":
            phases["recovery"]["durationNs"] += 1
        if case != "tampered":
            run["digest"] = digest({k: v for k, v in run.items() if k != "digest"})
        try:
            verify(changed, version, TRIALS)
        except ValueError as err:
            require(reason in str(err), f"B33 {case} failed for the wrong reason: {err}")
            continue
        raise ValueError(f"B33 {case} passed unexpectedly")


def now():
    return datetime.now(timezone.utc).isoformat()


def collect(version, count, out):
    image = IMAGES[version]
    pins = cpus()
    info = execute(["docker", "info", "--format", "{{.CgroupVersion}} {{.ServerVersion}}"])
    require(info.startswith("2 ") and platform.machine() == "x86_64", "Linux amd64 cgroup v2 required")
    data = {"SPDX-FileCopyrightText": "2026 FredericCJ", "SPDX-License-Identifier": "MPL-2.0",
            "version": version, "image": image, "source": sources(), "target": "linux/amd64",
            "kernel": platform.release(), "docker": info.split()[1], "cpus": pins, "exclusive": False,
            "sampling": "phase boundaries through worker close",
            "cpu": next(line.split(":", 1)[1].strip() for line in Path("/proc/cpuinfo").read_text().splitlines()
                        if line.startswith("model name")), "shape": SHAPE, "limits": LIMITS, "runs": []}
    with tempfile.TemporaryDirectory() as tmp:
        data["tests"] = execute([*BASE, "--user", f"{os.getuid()}:{os.getgid()}",
            "--tmpfs=/tmp:exec,size=2g", "-e", "HOME=/tmp", "-e", "GOMAXPROCS=4",
            "-e", "GOPROXY=off", "-e", "GOTOOLCHAIN=local", "-e", "GOWORK=off",
            "-v", f"{SOURCE}:/src:ro", "-v", f"{tmp}:/out", "-w", "/src", image, "sh", "-c", BUILD])
        data["binary"] = sha(Path(tmp, "worker").read_bytes())
        for i in range(count):
            cid = Path(tmp, f"cid-{i}")
            launch_id = uuid.uuid4().hex
            started = now()
            raw = json.loads(execute([*BASE, "--user=10001:10001", f"--cidfile={cid}",
                f"--cpuset-cpus={pins}", "--cpus=2", "--memory=256m", "--memory-swap=256m",
                "-e", "GOMAXPROCS=2", "-e", "GOGC=100", "-e", "GOMEMLIMIT=160MiB",
                "-v", f"{tmp}/worker:/worker:ro", image, "/worker"]))
            raw["finished"] = now()
            raw["binary"] = data["binary"]
            raw["trial"] = {"id": launch_id, "job": cid.read_text().strip(), "started": started,
                            "input": inputs(), "ledger": {}, "phases": raw.pop("phases")}
            raw["digest"] = digest(raw)
            data["runs"].append(raw)
            print(f"B33 {version} run {i+1}/{count}", flush=True)
    verify(data, version, count)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(data, allow_nan=False).replace(' {"cgroup":', '\n{"cgroup":') + "\n")


def tables(data, values):
    print("worst per-trial values", {k: (min if k == "minOpsPerSecond" else max)(v[k] for v in values)
                                      for k in LIMITS})
    print("medians per phase, p99 upper ns, operations/s, automatic GC, CPU ms, live MiB, RSS MiB, cgroup MiB")
    for name in SHAPE:
        rows = [run["trial"]["phases"][name] for run in data["runs"]]
        print(name, median(conformity.percentile(p["latencyNs"], p["operations"]) for p in rows),
              round(median(p["operations"] * 1e9 / p["durationNs"] for p in rows)),
              median(p["gcCycles"] for p in rows), round(median(p["gcCPUSeconds"] for p in rows)*1e3, 3),
              *(round(median(p[k] for p in rows)/MIB, 3) for k in ("liveBytes", "rssBytes", "cgroupBytes")))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("version", nargs="?", choices=IMAGES)
    parser.add_argument("--release", action="store_true", help="use ten independent containers")
    parser.add_argument("--out", type=Path)
    parser.add_argument("--verify", action="store_true", help="check both committed datasets offline")
    parser.add_argument("--tables", action="store_true")
    args = parser.parse_args()
    if args.verify and not (args.version or args.out or args.release):
        for version in IMAGES:
            data = conformity.load(ROOT / f"evidence/continuous/{version}.json")
            values = verify(data, version, TRIALS)
            negative_controls(data, version)
            print(f"PASS B33 {version} {TRIALS} independent launches, 8 rejected mutations")
            if args.tables:
                tables(data, values)
    elif args.version and not (args.verify or args.tables):
        collect(args.version, TRIALS if args.release else 1,
                args.out or ROOT / f"build/continuous-{args.version}.json")
    else:
        parser.error("specify a Go version or --verify")


if __name__ == "__main__":
    main()
