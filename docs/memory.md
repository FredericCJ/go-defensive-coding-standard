<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Allocation, retention and garbage collection

**B17–B22 · 17 December 2026 JST · Linux amd64**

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
| 1.26.12 B17 | 1.58 / 1.10 | 24.56 / 8.30 | 331 / 589 | 32128 / 8192 | 8.00 / 1.00 |
| 1.26.12 B18 | 0.28 / 0.34 | 0.42 / 0.51 | 3136 / 2594 | 0 / 0 | 0.00 / 0.00 |
| 1.26.12 B19 | 1.04 / 0.31 | 7.33 / 0.37 | 567 / 2844 | 8192 / 0 | 1.00 / 0.00 |
| 1.26.12 B20 | 0.97 / 0.69 | 8.86 / 5.09 | 656 / 679 | 8192 / 8256 | 1.00 / 2.00 |
| 1.26.12 B21 | 5.40 / 3.70 | 26.75 / 39.19 | 118 / 156 | 73728 / 73728 | 1.00 / 1.00 |
| 1.26.12 B22 | 0.42 / 0.41 | 0.68 / 0.68 | 2171 / 2216 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B17 | 1.63 / 1.12 | 26.13 / 6.03 | 332 / 570 | 32128 / 8192 | 8.00 / 1.00 |
| 1.27.5 B18 | 0.28 / 0.34 | 0.47 / 0.53 | 2997 / 2563 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B19 | 1.03 / 0.31 | 6.24 / 0.36 | 586 / 2868 | 8192 / 0 | 1.00 / 0.00 |
| 1.27.5 B20 | 1.36 / 0.77 | 8.28 / 5.20 | 632 / 640 | 8192 / 8256 | 1.00 / 2.00 |
| 1.27.5 B21 | 5.96 / 3.71 | 27.67 / 33.94 | 109 / 169 | 73728 / 73728 | 1.00 / 1.00 |
| 1.27.5 B22 | 0.43 / 0.42 | 0.69 / 0.69 | 2132 / 2146 | 0 / 0 | 0.00 / 0.00 |

### Steady collection and working set

The CPU estimates are milliseconds per 1,024 operations. Assist time
is part of GC CPU. Live and scannable heap are measured in MiB after
the checkpoint.

| Go and case | Auto GC | GC ms | Assist ms | Live | Scan |
|---|---|---|---|---|---|
| 1.26.12 B17 | 9.5 / 2 | 0.678 / 0.167 | 0.184 / 0.046 | 0.23 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.09 / 4.09 | 4.06 / 0.06 |
| 1.26.12 B19 | 2 / 0 | 0.167 / 0.000 | 0.053 / 0.000 | 0.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B20 | 2 / 2 | 0.162 / 0.160 | 0.050 / 0.049 | 1.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B21 | 3 / 12 | 0.221 / 0.768 | 0.051 / 0.185 | 20.17 / 20.17 | 0.06 / 0.06 |
| 1.26.12 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.10 / 0.10 | 0.06 / 0.06 |
| 1.27.5 B17 | 10 / 2 | 0.706 / 0.174 | 0.196 / 0.052 | 0.23 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.08 / 4.08 | 4.06 / 0.06 |
| 1.27.5 B19 | 2 / 0 | 0.166 / 0.000 | 0.049 / 0.000 | 0.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B20 | 2 / 2 | 0.182 / 0.184 | 0.057 / 0.062 | 1.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B21 | 3 / 12 | 0.252 / 0.787 | 0.059 / 0.192 | 20.16 / 20.16 | 0.06 / 0.06 |
| 1.27.5 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.09 / 0.09 | 0.06 / 0.06 |

### Retention and peaks

All values are in MiB. Cold, burst and recovered values are live heap.
RSS and cgroup values are the cumulative peaks through recovery. B22 B
also held 8 MiB externally in every phase and released the full amount.

| Go and case | Cold | Burst | Recovered | RSS | Cgroup |
|---|---|---|---|---|---|
| 1.26.12 B17 | 0.23 / 0.23 | 0.35 / 0.35 | 0.23 / 0.23 | 7.41 / 7.41 | 7.77 / 8.75 |
| 1.26.12 B18 | 4.09 / 4.09 | 4.09 / 4.09 | 4.09 / 4.09 | 7.50 / 7.55 | 7.64 / 7.79 |
| 1.26.12 B19 | 0.22 / 0.23 | 0.22 / 0.22 | 0.22 / 0.23 | 7.22 / 6.86 | 7.76 / 7.39 |
| 1.26.12 B20 | 0.47 / 0.22 | 16.22 / 0.23 | 1.22 / 0.23 | 20.59 / 7.51 | 21.18 / 8.52 |
| 1.26.12 B21 | 20.17 / 20.17 | 20.28 / 20.28 | 20.17 / 20.17 | 43.57 / 29.93 | 43.97 / 30.08 |
| 1.26.12 B22 | 8.10 / 0.10 | 8.10 / 0.10 | 8.10 / 0.10 | 11.38 / 11.18 | 11.62 / 11.51 |
| 1.27.5 B17 | 0.23 / 0.22 | 0.34 / 0.34 | 0.23 / 0.23 | 12.07 / 7.82 | 11.78 / 7.80 |
| 1.27.5 B18 | 4.08 / 4.08 | 4.08 / 4.08 | 4.08 / 4.08 | 8.01 / 7.91 | 7.70 / 7.67 |
| 1.27.5 B19 | 0.22 / 0.22 | 0.22 / 0.22 | 0.22 / 0.22 | 7.80 / 7.43 | 7.62 / 7.46 |
| 1.27.5 B20 | 0.47 / 0.22 | 16.22 / 0.22 | 1.22 / 0.23 | 21.14 / 7.80 | 20.71 / 7.63 |
| 1.27.5 B21 | 20.16 / 20.16 | 20.28 / 20.28 | 20.16 / 20.16 | 43.87 / 30.38 | 43.49 / 29.98 |
| 1.27.5 B22 | 8.09 / 0.09 | 8.09 / 0.09 | 8.09 / 0.09 | 11.93 / 11.66 | 11.60 / 11.20 |

### Independent microbenchmarks

Each row summarizes ten separate benchmark processes for one toolchain,
case and side. Times are the median and the full observed range, both in
nanoseconds per operation. Memory columns give medians. The spread in
B17 A shows why one timing run is a poor basis for setting a budget.
The measured allocation counts were stable across repetitions.

| Go and case | Side | Median ns/op | Range ns/op | B/op | Alloc/op |
|---|---|---|---|---|---|
| 1.26.12 B17 | A | 2603.50 | 2378.0–5415.0 | 32128 | 8 |
| 1.26.12 B19 | A | 907.50 | 800.7–1683.0 | 8192 | 1 |
| 1.26.12 B17 | B | 975.20 | 923.0–1322.0 | 8192 | 1 |
| 1.26.12 B19 | B | 290.55 | 285.1–299.5 | 0 | 0 |
| 1.27.5 B17 | A | 2601.50 | 2430.0–3281.0 | 32128 | 8 |
| 1.27.5 B19 | A | 933.70 | 866.7–1226.0 | 8192 | 1 |
| 1.27.5 B17 | B | 987.25 | 919.3–2515.0 | 8192 | 1 |
| 1.27.5 B19 | B | 292.50 | 288.2–301.7 | 0 | 0 |

### Checkpoints and worst observations

The B18 column compares median steady checkpoint durations. The other
columns retain the largest individual phase p99 and the largest cgroup
reading across all cases, variants, rounds and phases for each compiler.

| Go | B18 checkpoint µs | Worst p99 ms | Peak cgroup MiB |
|---|---|---|---|
| 1.26.12 | 411 / 75 | 0.536 | 51.87 |
| 1.27.5 | 400 / 78 | 0.189 | 44.62 |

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
from 411 to 75 µs on Go 1.26.12 and from 400 to 78 µs on Go 1.27.5.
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
cgroup peaks by 13.89 and 13.51 MiB respectively. Steady automatic cycles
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

B19 B produced the highest phase p99 during the burst in round two on
Go 1.26.12 and round four on Go 1.27.5. Both cgroup maxima came from
B21 A during recovery in round eight. We kept all readings. CPU load,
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
