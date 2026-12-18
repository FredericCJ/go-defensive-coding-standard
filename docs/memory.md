<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Allocation, retention and garbage collection

**B17–B22 · 18 December 2026 JST · Linux amd64**

A 64-byte slice can keep an entire 128 KiB frame alive. In the burst test,
keeping 128 such views retained about 16 MiB more live heap than keeping
independent 64-byte copies. Counting allocations alone would have favored
the views. The same distinction matters when moving data out of the Go
heap. A smaller live heap can coexist with a similar container peak.

## Questions and expectations

Each comparison processes the same synthetic input and checks the same
output. A is the control and B changes one design choice.

| Case | A and B | Expected effect |
|---|---|---|
| B17 | Append 512-byte chunks to a nil slice or reserve the exact admitted length | Preallocation reduces copies, bytes and allocations per operation. |
| B18 | Traverse 262,144 contiguous nodes by pointer or by typed index | Removing pointers reduces scannable heap at similar live size. Extra indexing may cost time. |
| B19 | Allocate scratch on each request or reuse one local buffer of at most 16 KiB | Reuse saves steady allocations. Oversized bursts still allocate. |
| B20 | Save a full-slice expression limiting capacity to 64 bytes or copy those bytes into a 128-slot ring | Copying costs another allocation and avoids retaining the input frame. |
| B21 | Set a 160 MiB or 32 MiB Go memory limit with 20 MiB held live | A tighter limit reduces peak memory and may increase collection frequency and assist work. |
| B22 | Touch a Go byte slice or a private anonymous Linux mapping, each 8 MiB | The mapping moves eight MiB into external accounting. Both must be backed by resident pages. |

## Procedure and acceptance criteria

The reference host used Docker Engine 29.10.2, Linux 7.0.0-48-generic
and an Intel Core i9-12900K. Each compiler built a Go 1.26.0 language
module from the standard library alone. The Go 1.26.12 and 1.27.5
Debian Trixie images are pinned by digest in `internal/memory/runner.go`.
A separate container checked formatting, ran `go vet` and `go test -race`,
then built ordinary workload and Go benchmark binaries. Compilation
and race instrumentation were outside every measured run.

A trial used a fresh network-disabled, read-only, unprivileged container.
The runner set affinity to logical CPUs 12 and 14, a two-CPU quota,
`GOMAXPROCS=2`, a 256 MiB cgroup v2 memory ceiling, zero swap allowance,
128 tasks and `GOGC=100`. The Go limit was 160 MiB except in B21 B.
Each compiler ran ten consecutive rounds. Each round ran B17 through B22
in order and then the two microbenchmarks. Each A/B pair alternated
order between rounds, five runs each way. The second compiler ran after
the first. There were 240 workload containers and 40 benchmark containers.

A trial constructed its state once and ran four phases in sequence.
Cold means the first 32 operations in the process. Steady means the next
1,024 operations. The burst ran 128 larger operations. Recovery ran 128
ordinary ones, enough to replace every ring slot. The ordinary and burst
sizes were 8 and 128 KiB. In B18 these correspond to 256 and 4,096 node
visits. B21 adds 64 KiB per operation and touches every page. B22 checks
two or 32 pages per operation after touching all pages at construction.

The runner declares post-collection live-heap ceilings of 2, 6, 2, 18,
22 and 10 MiB for B17 through B22 respectively. It allows at most 224 MiB
for each sampled process and container peak, leaving 32 MiB of headroom.
Only B22 B may hold external memory, exactly 8 MiB during work and zero
after close. A phase must reach 500 operations/s and stay within 25 ms
at p99. These broad stall checks and the live-byte ceilings apply to this
calibration workload. An adopting service needs its own hardware,
concurrency, realistic load, budgets and rollback criteria.

An invalid control setting, failed test, output mismatch, unclosed mapping,
memory ceiling event or missed budget fails collection. The offline
verifier also compares the ordered output digests across both compilers.
Each digest folds operation checksums or traversal sums in sequence.
This tests equivalence on the exercised inputs only.

## Measurement

- Per operation, a monotonic clock measures the call. The phase clock
  includes instrumentation and digest work. Construction time is separate.
  Throughput divides operations by phase duration. Percentiles use nearest
  rank within each trial. Tables report medians of ten trial values.
- Differences in `runtime.MemStats.TotalAlloc` and `Mallocs` include runtime
  activity. Divide by operations for allocation cost or elapsed seconds for
  allocation rate. The independent Go benchmarks isolate B17 and B19 with
  8 KiB inputs, `testing.B.Loop`, allocation reporting and 100 ms targets.
- The [runtime metrics](https://pkg.go.dev/runtime/metrics) provide automatic
  GC cycle counts and estimates of GC and mark-assist CPU time. CPU counters
  can update at collection boundaries. A short zero delta gives little
  information about long-term GC cost.
- After each timed window the harness requests one collection with the
  working set held reachable. It records the live heap, scannable heap and
  checkpoint duration. The latter includes waiting and collection work.
  The requests influence the next phase and deliberately isolate retained
  state. They are laboratory controls, unsuitable as production remedies.
- Linux `/proc/self/status` supplies the process RSS high-water mark.
  The cgroup supplies `memory.peak` and memory events. Both peaks accumulate
  through the checkpoint, before reporting and exit. Accounting boundaries
  differ. Adding either peak to live or mapped bytes would double count
  storage. External bytes are the adapter's outstanding reservation.

## Results

Both compilers passed formatting, vet, race and failure-path tests. All
960 workload phases met their budgets. Outputs matched across designs
and compilers. Paired cells give **A / B**. Rounding a small median to zero
does not exclude isolated runtime allocations.

### Steady work

Throughput is in thousands of operations per second. Latencies are in
microseconds. Allocation counts include the process-wide background cost.

| Go and case | p50 µs | p99 µs | kops/s | B/op | Alloc/op |
|---|---|---|---|---|---|
| 1.26.12 B17 | 2.09 / 1.50 | 27.47 / 8.61 | 257 / 490 | 32128 / 8192 | 8.00 / 1.00 |
| 1.26.12 B18 | 0.33 / 0.37 | 0.59 / 0.58 | 2598 / 2379 | 0 / 0 | 0.00 / 0.00 |
| 1.26.12 B19 | 1.51 / 0.31 | 9.07 / 0.40 | 480 / 2796 | 8192 / 0 | 1.00 / 0.00 |
| 1.26.12 B20 | 1.45 / 0.96 | 8.98 / 7.39 | 577 / 557 | 8192 / 8256 | 1.00 / 2.00 |
| 1.26.12 B21 | 6.96 / 4.67 | 33.18 / 51.54 | 98 / 139 | 73728 / 73728 | 1.00 / 1.00 |
| 1.26.12 B22 | 0.54 / 0.54 | 0.90 / 0.93 | 1690 / 1665 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B17 | 2.47 / 1.35 | 32.34 / 7.41 | 226 / 544 | 32128 / 8192 | 8.00 / 1.00 |
| 1.27.5 B18 | 0.31 / 0.37 | 0.53 / 0.58 | 2763 / 2306 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B19 | 1.12 / 0.31 | 7.30 / 0.39 | 538 / 2806 | 8192 / 0 | 1.00 / 0.00 |
| 1.27.5 B20 | 0.98 / 0.90 | 9.87 / 5.24 | 535 / 602 | 8192 / 8256 | 1.00 / 2.00 |
| 1.27.5 B21 | 6.77 / 4.46 | 34.61 / 49.68 | 100 / 137 | 73728 / 73728 | 1.00 / 1.00 |
| 1.27.5 B22 | 0.45 / 0.49 | 0.74 / 0.80 | 2021 / 1864 | 0 / 0 | 0.00 / 0.00 |

### Steady collection and working set

The CPU estimates are milliseconds per 1,024 operations. Assist time
is part of GC CPU. Live and scannable heap are measured in MiB after
the checkpoint.

| Go and case | Auto GC | GC ms | Assist ms | Live | Scan |
|---|---|---|---|---|---|
| 1.26.12 B17 | 10 / 2 | 0.763 / 0.198 | 0.195 / 0.062 | 0.23 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.09 / 4.09 | 4.06 / 0.06 |
| 1.26.12 B19 | 2 / 0 | 0.207 / 0.000 | 0.064 / 0.000 | 0.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B20 | 2 / 2 | 0.203 / 0.214 | 0.057 / 0.065 | 1.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B21 | 3 / 12 | 0.317 / 0.942 | 0.077 / 0.261 | 20.17 / 20.17 | 0.06 / 0.06 |
| 1.26.12 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.10 / 0.10 | 0.06 / 0.06 |
| 1.27.5 B17 | 9.5 / 2 | 0.853 / 0.188 | 0.227 / 0.058 | 0.23 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.08 / 4.08 | 4.06 / 0.06 |
| 1.27.5 B19 | 2 / 0 | 0.193 / 0.000 | 0.058 / 0.000 | 0.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B20 | 2 / 2 | 0.211 / 0.206 | 0.064 / 0.062 | 1.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B21 | 3 / 12 | 0.324 / 1.055 | 0.079 / 0.303 | 20.16 / 20.16 | 0.06 / 0.06 |
| 1.27.5 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.09 / 0.09 | 0.06 / 0.06 |

### Retention and peaks

All values are in MiB. Cold, burst and recovered values are live heap.
RSS and cgroup values are the cumulative peaks through recovery. B22 B
also held 8 MiB externally in every phase and released the full amount.

| Go and case | Cold | Burst | Recovered | RSS | Cgroup |
|---|---|---|---|---|---|
| 1.26.12 B17 | 0.23 / 0.23 | 0.35 / 0.35 | 0.23 / 0.23 | 8.47 / 7.30 | 8.55 / 7.34 |
| 1.26.12 B18 | 4.09 / 4.09 | 4.09 / 4.09 | 4.09 / 4.09 | 7.50 / 7.45 | 7.19 / 7.53 |
| 1.26.12 B19 | 0.22 / 0.23 | 0.22 / 0.22 | 0.22 / 0.23 | 7.46 / 6.86 | 7.66 / 7.00 |
| 1.26.12 B20 | 0.47 / 0.22 | 16.22 / 0.23 | 1.22 / 0.23 | 20.51 / 7.62 | 20.53 / 7.93 |
| 1.26.12 B21 | 20.17 / 20.17 | 20.28 / 20.28 | 20.17 / 20.17 | 43.52 / 29.77 | 43.71 / 30.04 |
| 1.26.12 B22 | 8.10 / 0.10 | 8.10 / 0.10 | 8.10 / 0.10 | 11.43 / 11.16 | 11.59 / 11.09 |
| 1.27.5 B17 | 0.23 / 0.22 | 0.34 / 0.34 | 0.23 / 0.23 | 11.39 / 7.98 | 10.62 / 7.63 |
| 1.27.5 B18 | 4.08 / 4.08 | 4.08 / 4.08 | 4.08 / 4.08 | 7.92 / 7.88 | 7.40 / 7.45 |
| 1.27.5 B19 | 0.22 / 0.22 | 0.22 / 0.22 | 0.22 / 0.22 | 7.84 / 7.49 | 7.81 / 7.38 |
| 1.27.5 B20 | 0.47 / 0.22 | 16.22 / 0.22 | 1.22 / 0.23 | 21.11 / 8.30 | 20.54 / 7.90 |
| 1.27.5 B21 | 20.16 / 20.16 | 20.28 / 20.28 | 20.16 / 20.16 | 43.99 / 30.47 | 43.52 / 30.12 |
| 1.27.5 B22 | 8.09 / 0.09 | 8.09 / 0.09 | 8.09 / 0.09 | 12.01 / 11.63 | 11.76 / 11.29 |

### Independent microbenchmarks

Each row summarizes ten separate benchmark processes for one toolchain,
case and side. Times are the median and the full observed range, both in
nanoseconds per operation. Memory columns give medians. The spread in
B17 A shows why one timing run is a poor basis for setting a budget.
The measured allocation counts were stable across repetitions.

| Go and case | Side | Median ns/op | Range ns/op | B/op | Alloc/op |
|---|---|---|---|---|---|
| 1.26.12 B17 | A | 3599.50 | 2544.0–11149.0 | 32128 | 8 |
| 1.26.12 B19 | A | 1179.50 | 954.6–2861.0 | 8192 | 1 |
| 1.26.12 B17 | B | 1272.50 | 1102.0–2365.0 | 8192 | 1 |
| 1.26.12 B19 | B | 303.80 | 297.5–376.0 | 0 | 0 |
| 1.27.5 B17 | A | 3274.50 | 2396.0–3785.0 | 32128 | 8 |
| 1.27.5 B19 | A | 1076.00 | 978.1–1244.0 | 8192 | 1 |
| 1.27.5 B17 | B | 1121.00 | 974.5–1495.0 | 8192 | 1 |
| 1.27.5 B19 | B | 309.40 | 292.1–357.2 | 0 | 0 |

### Checkpoints and worst observations

The B18 column compares median steady checkpoint durations. The other
columns retain the largest individual phase p99 and the largest cgroup
reading across all cases, variants, rounds and phases for each compiler.

| Go | B18 checkpoint µs | Worst p99 ms | Peak cgroup MiB |
|---|---|---|---|
| 1.26.12 | 575 / 97 | 0.340 | 45.08 |
| 1.27.5 | 555 / 97 | 3.122 | 44.00 |

## Decisions supported by the experiments

**B17 · MEM-01, MEM-04.** Both paths bound the chunk count against the
owned source length divided by 512 before multiplying. Tests cover zero,
the exact limit, one over, integer extremes, multiplication overflow inputs
and incomplete chunks. Only the candidate reserves exactly that length.
This saved seven allocations and 23,936 bytes per ordinary operation.
Keep bounds mandatory even when the performance benefit is small.
The experiment used one in-flight request. A production admission check
must also account for concurrency and other storage.

**B18 · MEM-05.** Both graphs occupy about 4 MiB. Typed indexes removed
about 4 MiB of scannable heap and shortened the median steady checkpoint
from 575 to 97 µs on Go 1.26.12 and from 555 to 97 µs on Go 1.27.5.
Ordinary traversal throughput fell on both compilers. The
[Go GC guide](https://go.dev/doc/gc-guide)
explains how pointer layout affects scanning. This trade-off supports
profiling before changing a representation. An indexed graph also needs
explicit identity and invalidation rules when nodes can disappear.

**B19 · MEM-02, MEM-06, MEM-07.** The single owner computes a checksum,
clears the used bytes and retains at most 16 KiB. Alternating payloads
exercise sentinel bytes and changes in length. With 8 KiB work, reuse
eliminated the median steady allocation. During the burst both designs
allocated about 128 KiB per operation. The candidate discarded oversized
buffers. This test covers local ownership. It cannot establish cross-tenant
erasure, safe concurrent borrowing or a hit rate for
[`sync.Pool`](https://pkg.go.dev/sync#Pool), whose entries may disappear.

**B20 · MEM-02, MEM-03, MEM-08.** Limiting capacity prevented appending
into the rest of a frame but left it reachable. Copying raised the steady
median from one allocation to two and kept the ring's payload to 8 KiB.
The original design recovered after overwriting all 128 slots. A queue
that drains slowly could retain the burst for much longer. The ring
exercises eviction and recovery. Cancellation, pending requests and
concurrent shutdown require additional service tests.

**B21 · MEM-09, MEM-10, MEM-13, MEM-14.** The tighter limit cut median
cgroup peaks by 13.67 and 13.40 MiB respectively. Steady automatic cycles
rose from three to twelve. Throughput improved at the cost of higher p99
latency and GC CPU. Compare both with deployment targets and roll back on
regression. The [Go memory limit](https://pkg.go.dev/runtime/debug#SetMemoryLimit)
is soft and excludes direct mappings. Two limits at fixed GOGC cannot
identify a general optimum.

**B22 · MEM-11, MEM-12, MEM-13.** One owner reserves up to 8 MiB of
page-aligned storage, rejects excess work and stores no Go pointers
there. Both the mapping and Go slice return only checksums through a
synchronous API. The adapter blocks access before `Munmap`. A failed
release fails the trial and leaves the region charged and inaccessible
until a successful retry. Tests cover allocation failure, cancellation
after acquisition, retry, repeated close and access after close. There
are no concurrent users to drain.

The mapping saved 8 MiB of Go live heap, yet each container still needed
about 12 MiB. This workload supplies no compelling case for external
allocation. Shipping the adapter requires review, a combined memory
budget and a demonstrated benefit or interoperability need.

## Limits and reproduction

The highest phase p99 came during the burst for B20 B in round three
on Go 1.26.12 and B17 A in round four on Go 1.27.5. The largest cgroup
peaks came from B21 A during recovery in rounds one and two,
respectively. We kept all readings. CPU load,
frequency changes and kernel accounting may affect these short trials.
They cannot rank compilers or predict production tails.

Build from the repository root. The offline check verifies the protocol
and compares all eight result tables for this study and B33.

```sh
go build -o build/bin/gdcsdev ./cmd/gdcsdev
build/bin/gdcsdev tables --check
```

Use a disposable Linux amd64 checkout with Docker and cgroup v2.
Set two available CPUs or omit the export for the first two allowed.
Release runs replace `evidence/repeat/`. Omit `--release` for a smoke
pair under `build/repeat/`. Review the prose after regenerating tables.

```sh
export GDCS_MEMORY_CPUS=12,14
build/bin/gdcsdev memory 1.26.12 --release
build/bin/gdcsdev memory 1.27.5 --release
build/bin/gdcsdev tables
```

The records include machine settings, hashes, counters and benchmark
logs. Running `build/bin/gdcsdev tables` alone also exports these logs for
optional [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)
comparisons. Installation requires a module cache or proxy.

```sh
rev=v0.0.0-20261209194708-331cfee220ce
GOBIN="$PWD/build/bin" go install "golang.org/x/perf/cmd/benchstat@$rev"
cd build/benchstat
../bin/benchstat 1.26.12-A.txt 1.26.12-B.txt
../bin/benchstat 1.27.5-A.txt 1.27.5-B.txt
```
