# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Rebuild, run and audit the Linux B17–B22 allocation and GC experiments."""

import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
from statistics import median
import platform
import re
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SRC = ROOT / "tests/memory/testdata"
IMAGES = {
    "1.26.12": "golang:1.26.12-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9",
    "1.27.5": "golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c",
}
MIB = 1 << 20
# Calibration envelopes. Generous stalls guard, no expectations about which side wins.
LIVE_MIB = {"B17": 2, "B18": 6, "B19": 2, "B20": 18, "B21": 22, "B22": 10}
PEAK_MIB = 224
MAX_P99_NS = 25_000_000
MIN_OPS_PER_SECOND = 500
PHASES = {"cold": 32, "steady": 1024, "burst": 128, "recovery": 128}
PAIRS = 10
BENCH = ["-test.run=^$", "-test.bench=^BenchmarkWork$", "-test.benchmem", "-test.benchtime=100ms"]
BASE = ["docker", "run", "--rm", "--read-only", "--network=none", "--cap-drop=ALL",
        "--security-opt=no-new-privileges", "--pids-limit=128", "--platform=linux/amd64"]
BUILD = """
set -eu
test -z "$(gofmt -l .)"
go vet ./...
go test -count=1 -race ./...
go build -trimpath -o /out/work .
go test -c -trimpath -o /out/micro .
"""


def require(value, reason):
    if not value:
        raise ValueError(reason)


def execute(args):
    return subprocess.run(args, text=True, stdout=subprocess.PIPE, check=True, timeout=300).stdout.strip()


def source_hashes():
    files = [Path(__file__).resolve(), *sorted(SRC.glob("*.go")), SRC / "go.mod"]
    return {str(f.relative_to(ROOT)): hashlib.sha256(f.read_bytes()).hexdigest() for f in files}


def order(pair):
    return "AB" if pair % 2 == 0 else "BA"


def limit(work, variant):
    return 32 if work == "B21" and variant == "B" else 160


def cpus():
    raw = os.getenv("GDCS_MEMORY_CPUS")
    cores = [int(n) for n in raw.split(",")] if raw else sorted(os.sched_getaffinity(0))[:2]
    require(len(cores) == 2 and cores[0] < cores[1], "Select two ascending logical CPUs")
    return f"{cores[0]}-{cores[1]}" if cores[1] == cores[0] + 1 else f"{cores[0]},{cores[1]}"


def check_trial(row, version, pins, work, variant):
    context = f"{version} {work}/{variant}"
    require(row["Go"] == f"go{version}" and row["Procs"] == 2 and row["GOGC"] == 100, context)
    require(row["Limit"] == limit(work, variant)*MIB, f"{context} memory limit")
    require(row["ClosedBytes"] == 0 and row["InitNs"] > 0, f"{context} lifecycle")
    cg = row["Cgroup"]
    require(cg["cpuset.cpus.effective"] == pins and cg["cpu.max"] == "200000 100000", f"{context} CPUs")
    require(cg["memory.max"] == str(256*MIB) and cg["memory.swap.max"] == "0", f"{context} memory")
    events = dict(line.split() for line in cg["memory.events"].splitlines())
    require(all(events[k] == "0" for k in ("max", "oom", "oom_kill")), f"{context} pressure")
    external = 8*MIB if work == "B22" and variant == "B" else 0
    for count, s in zip(PHASES.values(), row["Samples"], strict=True):
        require(s["Ops"] == count and 0 < s["P50Ns"] <= s["P99Ns"] <= s["Ns"], f"{context} times")
        require(s["P99Ns"] <= MAX_P99_NS and count*1e9/s["Ns"] >= MIN_OPS_PER_SECOND, f"{context} stall")
        require(s["CheckpointNs"] > 0 and s["External"] == external, f"{context} accounting")
        require(0 < s["Live"] <= LIVE_MIB[work]*MIB and s["Scan"] > 0, f"{context} retained")
        require(all(0 < s[k] <= PEAK_MIB*MIB for k in ("RSS", "Cgroup")), f"{context} peak")
        require(all(s[k] >= 0 for k in ("AutoGC", "Objects", "Bytes", "GCNs", "AssistNs")), context)
    return [s["Digest"] for s in row["Samples"]]


def verify(data, version, pairs):
    require(data["go"] == version and data["image"] == IMAGES[version], "Toolchain mismatch")
    require(data["sha256"] == source_hashes(), "Calibration source changed")
    require(data["phases"] == PHASES and data["liveMiB"] == LIVE_MIB and data["peakMiB"] == PEAK_MIB, "Protocol")
    require(data["tests"].startswith("ok") and len(data["pairs"]) == pairs, "Test record")
    expected = {}
    for i, group in enumerate(data["pairs"]):
        require(group["order"] == order(i), "Pair order")
        for v in order(i):
            log = group["micro"][v]
            for work in ("B17", "B19"):
                require(re.search(rf"^BenchmarkWork/{work}-2\s+\d+.*allocs/op$", log, re.M), f"micro {work}")
            require(log.endswith("PASS"), "micro result")
            for work in LIVE_MIB:
                digest = check_trial(group[work][v], version, data["cpus"], work, v)
                require(digest == expected.setdefault(work, digest), f"{work} changed output")
    return expected


def collect(version, pairs, out):
    pins = cpus()
    image = IMAGES[version]
    info = execute(["docker", "info", "--format", "{{.CgroupVersion}} {{.ServerVersion}}"])
    require(info.startswith("2 ") and platform.machine() == "x86_64", "Linux amd64 and cgroup v2 required")
    data = {
        "SPDX-FileCopyrightText": "2026 FredericCJ", "SPDX-License-Identifier": "MPL-2.0",
        "started": datetime.now(timezone.utc).isoformat(), "go": version, "image": image,
        "sha256": source_hashes(), "docker": info.split()[1], "kernel": platform.release(),
        "cpu": next(line.split(":", 1)[1].strip() for line in Path("/proc/cpuinfo").read_text().splitlines()
                    if line.startswith("model name")), "cpus": pins, "phases": PHASES,
        "peakMiB": PEAK_MIB, "liveMiB": LIVE_MIB, "pairs": [],
    }
    with tempfile.TemporaryDirectory() as directory:
        data["tests"] = execute([*BASE, "--user", f"{os.getuid()}:{os.getgid()}",
            "--tmpfs=/tmp:exec,size=2g", "-e", "HOME=/tmp", "-e", "GOMAXPROCS=4",
            "-e", "GOPROXY=off", "-e", "GOTOOLCHAIN=local", "-e", "GOWORK=off",
            "-v", f"{SRC}:/src:ro", "-v", f"{directory}:/out", "-w", "/src", image, "sh", "-c", BUILD])
        data["binaries"] = {name: hashlib.sha256((Path(directory)/name).read_bytes()).hexdigest()
                            for name in ("micro", "work")}
        base = [*BASE, "--user=10001:10001", f"--cpuset-cpus={pins}", "--cpus=2",
                "--memory=256m", "--memory-swap=256m", "-e", "GOMAXPROCS=2", "-e", "GOGC=100",
                "-v", f"{directory}/work:/work:ro", "-v", f"{directory}/micro:/micro:ro"]
        for i in range(pairs):
            pair = {"order": order(i)}
            for work in [*LIVE_MIB, "micro"]:
                pair[work] = {}
                for v in pair["order"]:
                    launch = [*base, "-e", f"GOMEMLIMIT={limit(work, v)}MiB", "-e", f"VARIANT={v}", image]
                    if work == "micro":
                        pair[work][v] = execute([*launch, "/micro", *BENCH])
                    else:
                        row = json.loads(execute([*launch, "/work", work, v]))
                        check_trial(row, version, pins, work, v)
                        pair[work][v] = row
            data["pairs"].append(pair)
            print(f"{version} completed pair {i+1}/{pairs}", flush=True)
    data["finished"] = datetime.now(timezone.utc).isoformat()
    verify(data, version, pairs)
    out.parent.mkdir(parents=True, exist_ok=True)
    # Keep each side of a trial on its own line without expanding every counter.
    encoded = json.dumps(data, ensure_ascii=False).replace(' {"Go":', '\n{"Go":')
    out.write_text(encoded + "\n")


def benchstat(data, executable):
    with tempfile.TemporaryDirectory() as directory:
        logs = []
        for v in "AB":
            log = Path(directory)/f"{v}.txt"
            log.write_text("\n".join(group["micro"][v] for group in data["pairs"])+"\n")
            logs.append(log)
        print(execute([executable, *logs]))


def tables(data):
    for index, phase in enumerate(PHASES):
        print(phase, "B/op allocs/op p50_ns p99_ns kops/s GC GC_ms assist_ms liveMiB scanMiB externalMiB RSSMiB cgroupMiB")
        for work in LIVE_MIB:
            for v in "AB":
                rows = [pair[work][v]["Samples"][index] for pair in data["pairs"]]
                count = PHASES[phase]
                def field(key):
                    return median(row[key] for row in rows)
                metrics = [field("Bytes")/count, field("Objects")/count, field("P50Ns"), field("P99Ns"),
                           median(count*1e6/row["Ns"] for row in rows), field("AutoGC"),
                           field("GCNs")/1e6, field("AssistNs")/1e6,
                           *(field(key)/MIB for key in ("Live", "Scan", "External", "RSS", "Cgroup"))]
                print(work, v, *(round(n, 3) for n in metrics))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("version", nargs="?", choices=IMAGES)
    parser.add_argument("--release", action="store_true", help="run ten comparison pairs")
    parser.add_argument("--out", type=Path)
    parser.add_argument("--verify", action="store_true", help="audit both archived runs offline")
    parser.add_argument("--tables", action="store_true", help="show archived medians by phase")
    parser.add_argument("--benchstat", help="analyze archived Go microbenchmarks with this executable")
    args = parser.parse_args()
    if args.verify:
        if args.version or args.release or args.out:
            parser.error("--verify reads the two checked-in evidence files")
        digests = []
        for version in IMAGES:
            data = json.loads((ROOT/f"evidence/memory/{version}.json").read_text())
            digests.append(verify(data, version, PAIRS))
            print(f"PASS B17–B22 {version} {PAIRS} pairs")
            if args.tables:
                tables(data)
            if args.benchstat:
                benchstat(data, args.benchstat)
        require(digests[0] == digests[1], "Workload outputs differ between Go versions")
    elif args.version and not args.benchstat and not args.tables:
        collect(args.version, PAIRS if args.release else 1, args.out or ROOT/f"build/memory-{args.version}.json")
    else:
        parser.error("specify a toolchain version or --verify")


if __name__ == "__main__":
    main()
