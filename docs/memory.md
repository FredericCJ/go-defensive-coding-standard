<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Allocation, retention and garbage collection

**B17–B22 · 18 December 2026 JST · Linux amd64 · RC3 calibration**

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
| 1.26.12 B17 | 1.68 / 1.08 | 25.00 / 5.84 | 314 / 586 | 32128 / 8192 | 8.00 / 1.00 |
| 1.26.12 B18 | 0.28 / 0.34 | 0.44 / 0.52 | 3043 / 2569 | 0 / 0 | 0.00 / 0.00 |
| 1.26.12 B19 | 0.97 / 0.31 | 5.25 / 0.36 | 594 / 2900 | 8192 / 0 | 1.00 / 0.00 |
| 1.26.12 B20 | 0.77 / 0.75 | 8.23 / 5.33 | 660 / 647 | 8192 / 8256 | 1.00 / 2.00 |
| 1.26.12 B21 | 5.75 / 3.75 | 25.60 / 37.87 | 113 / 160 | 73728 / 73728 | 1.00 / 1.00 |
| 1.26.12 B22 | 0.43 / 0.41 | 0.70 / 0.67 | 2131 / 2226 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B17 | 1.70 / 1.02 | 26.38 / 5.41 | 319 / 600 | 32128 / 8192 | 8.00 / 1.00 |
| 1.27.5 B18 | 0.28 / 0.34 | 0.45 / 0.51 | 3060 / 2575 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B19 | 1.04 / 0.31 | 5.03 / 0.36 | 585 / 2892 | 8192 / 0 | 1.00 / 0.00 |
| 1.27.5 B20 | 1.17 / 0.70 | 8.02 / 4.86 | 647 / 665 | 8192 / 8256 | 1.00 / 2.00 |
| 1.27.5 B21 | 5.43 / 3.71 | 26.49 / 41.79 | 117 / 167 | 73728 / 73728 | 1.00 / 1.00 |
| 1.27.5 B22 | 0.41 / 0.41 | 0.68 / 0.67 | 2209 / 2210 | 0 / 0 | 0.00 / 0.00 |

### Steady collection and working set

The CPU estimates are milliseconds per 1,024 operations. Assist time
is part of GC CPU. Live and scannable heap are measured in MiB after
the checkpoint.

| Go and case | Auto GC | GC ms | Assist ms | Live | Scan |
|---|---|---|---|---|---|
| 1.26.12 B17 | 10 / 2 | 0.691 / 0.168 | 0.182 / 0.049 | 0.23 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.09 / 4.09 | 4.06 / 0.06 |
| 1.26.12 B19 | 2 / 0 | 0.163 / 0.000 | 0.049 / 0.000 | 0.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B20 | 2 / 2 | 0.164 / 0.171 | 0.050 / 0.053 | 1.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B21 | 3 / 12.5 | 0.231 / 0.852 | 0.048 / 0.250 | 20.17 / 20.17 | 0.06 / 0.06 |
| 1.26.12 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.10 / 0.10 | 0.06 / 0.06 |
| 1.27.5 B17 | 10 / 2 | 0.732 / 0.160 | 0.195 / 0.051 | 0.23 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.08 / 4.08 | 4.06 / 0.06 |
| 1.27.5 B19 | 2 / 0 | 0.174 / 0.000 | 0.053 / 0.000 | 0.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B20 | 2 / 2 | 0.177 / 0.180 | 0.058 / 0.058 | 1.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B21 | 3 / 12 | 0.231 / 0.759 | 0.051 / 0.198 | 20.16 / 20.16 | 0.06 / 0.06 |
| 1.27.5 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.09 / 0.09 | 0.06 / 0.06 |

### Retention and peaks

All values are in MiB. Cold, burst and recovered values are live heap.
RSS and cgroup values are the cumulative peaks through recovery. B22 B
also held 8 MiB externally in every phase and released the full amount.

| Go and case | Cold | Burst | Recovered | RSS | Cgroup |
|---|---|---|---|---|---|
| 1.26.12 B17 | 0.23 / 0.23 | 0.35 / 0.35 | 0.23 / 0.23 | 7.53 / 7.40 | 7.90 / 8.18 |
| 1.26.12 B18 | 4.09 / 4.09 | 4.09 / 4.09 | 4.09 / 4.09 | 7.55 / 7.48 | 7.76 / 8.15 |
| 1.26.12 B19 | 0.22 / 0.23 | 0.22 / 0.22 | 0.22 / 0.23 | 7.25 / 6.86 | 8.11 / 7.67 |
| 1.26.12 B20 | 0.47 / 0.22 | 16.22 / 0.23 | 1.22 / 0.23 | 20.52 / 7.23 | 21.02 / 8.20 |
| 1.26.12 B21 | 20.17 / 20.17 | 20.28 / 20.28 | 20.17 / 20.17 | 43.64 / 29.93 | 44.12 / 30.77 |
| 1.26.12 B22 | 8.10 / 0.10 | 8.10 / 0.10 | 8.10 / 0.10 | 11.44 / 11.17 | 11.84 / 12.95 |
| 1.27.5 B17 | 0.23 / 0.22 | 0.34 / 0.34 | 0.23 / 0.22 | 10.19 / 7.86 | 10.13 / 8.21 |
| 1.27.5 B18 | 4.08 / 4.08 | 4.08 / 4.08 | 4.08 / 4.08 | 7.94 / 7.86 | 7.75 / 7.66 |
| 1.27.5 B19 | 0.22 / 0.22 | 0.22 / 0.22 | 0.22 / 0.22 | 7.79 / 7.62 | 8.15 / 9.15 |
| 1.27.5 B20 | 0.47 / 0.22 | 16.22 / 0.22 | 1.22 / 0.23 | 21.18 / 7.98 | 21.18 / 8.04 |
| 1.27.5 B21 | 20.16 / 20.16 | 20.28 / 20.28 | 20.16 / 20.16 | 43.80 / 30.40 | 44.11 / 30.66 |
| 1.27.5 B22 | 8.09 / 0.09 | 8.09 / 0.09 | 8.09 / 0.09 | 11.93 / 11.64 | 11.82 / 11.77 |

### Independent microbenchmarks

Each row summarizes ten separate benchmark processes for one toolchain,
case and side. Times are the median and the full observed range, both in
nanoseconds per operation. Memory columns give medians. The spread in
B17 A shows why one timing run is a poor basis for setting a budget.
The measured allocation counts were stable across repetitions.

| Go and case | Side | Median ns/op | Range ns/op | B/op | Alloc/op |
|---|---|---|---|---|---|
| 1.26.12 B17 | A | 2603.00 | 2428.0–9058.0 | 32128 | 8 |
| 1.26.12 B19 | A | 890.95 | 853.6–1516.0 | 8192 | 1 |
| 1.26.12 B17 | B | 933.60 | 914.2–1990.0 | 8192 | 1 |
| 1.26.12 B19 | B | 290.30 | 289.8–304.2 | 0 | 0 |
| 1.27.5 B17 | A | 2542.50 | 2389.0–2773.0 | 32128 | 8 |
| 1.27.5 B19 | A | 884.80 | 838.1–925.9 | 8192 | 1 |
| 1.27.5 B17 | B | 930.80 | 909.0–1023.0 | 8192 | 1 |
| 1.27.5 B19 | B | 290.45 | 289.8–292.3 | 0 | 0 |

### Checkpoints and worst observations

The B18 column compares median steady checkpoint durations. The other
columns retain the largest individual phase p99 and the largest cgroup
reading across all cases, variants, rounds and phases for each compiler.

| Go | B18 checkpoint µs | Worst p99 ms | Peak cgroup MiB |
|---|---|---|---|
| 1.26.12 | 402 / 78 | 3.044 | 59.95 |
| 1.27.5 | 400 / 78 | 0.270 | 44.81 |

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
about 4 MiB of scannable heap. The steady checkpoint was shorter in nine
of ten pairs on Go 1.26.12 and eight on Go 1.27.5. Median checkpoint time
fell from about 400 µs to 78 µs on each compiler. Median traversal
throughput fell on both compilers. The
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
cgroup peaks by 13.35 MiB on Go 1.26.12 and 13.45 MiB on Go 1.27.5.
Median steady automatic cycles rose from three to 12.5 and 12 respectively.
Median throughput increased on both compilers. So did median GC CPU
and mark-assist time. Steady p99 increased in 19 of 20 pairs. An operator
watching only peak memory and throughput could miss the latency cost.
Check the trade-off against deployment targets and roll back on regression.
The [Go memory limit](https://pkg.go.dev/runtime/debug#SetMemoryLimit)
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

The mapping saved 8 MiB of Go live heap. Median container peaks for both
designs were between 11 and 13 MiB. On Go 1.26.12 the mapped design had
the higher median peak. This workload supplies no compelling case for external
allocation. Shipping the adapter requires review, a combined memory
budget and a demonstrated benefit or interoperability need.

## Limits and reproduction

The highest phase p99 for each compiler occurred during the B19 burst
in round four, in A on Go 1.26.12 and B on Go 1.27.5. The cgroup peaks
both came from B21 A. We first observed them during steady work in round
seven on Go 1.26.12 and the burst in round ten on Go 1.27.5. We kept all
readings. The host was shared. CPU affinity did not reserve the cores. Scheduling,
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
