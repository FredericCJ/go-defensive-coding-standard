<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Allocation, retention and garbage collection

**B17–B22 · 16 December 2026 · Linux amd64**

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
Debian Trixie images are pinned by digest in `ci/memory.py`. A separate
container checked formatting, ran `go vet` and `go test -race`, then built
ordinary workload and Go benchmark binaries. Compilation and race
instrumentation were outside every measured run.

A trial used a fresh network-disabled, read-only, unprivileged container.
The runner set affinity to logical CPUs 8 and 10, a two-CPU quota,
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
and compilers. Each cell gives **A / B**. Rounding a small median to zero
does not exclude isolated runtime allocations.

### Steady work

Throughput is in thousands of operations per second. Latencies are in
microseconds. Allocation counts include the process-wide background cost.

| Go and case | p50 µs | p99 µs | kops/s | B/op | Alloc/op |
|---|---|---|---|---|---|
| 1.26.12 B17 | 1.65 / 1.13 | 25.15 / 8.30 | 313 / 560 | 32128 / 8192 | 8.00 / 1.00 |
| 1.26.12 B18 | 0.28 / 0.35 | 0.45 / 0.54 | 3086 / 2517 | 0 / 0 | 0.00 / 0.00 |
| 1.26.12 B19 | 1.01 / 0.31 | 7.98 / 0.36 | 556 / 2869 | 8192 / 0 | 1.00 / 0.00 |
| 1.26.12 B20 | 1.53 / 0.77 | 8.59 / 6.07 | 608 / 639 | 8192 / 8256 | 1.00 / 2.00 |
| 1.26.12 B21 | 6.35 / 3.72 | 34.20 / 40.47 | 103 / 152 | 73728 / 73728 | 1.00 / 1.00 |
| 1.26.12 B22 | 0.44 / 0.43 | 0.74 / 0.70 | 2080 / 2121 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B17 | 1.62 / 1.12 | 26.69 / 8.14 | 323 / 566 | 32128 / 8192 | 8.00 / 1.00 |
| 1.27.5 B18 | 0.28 / 0.34 | 0.46 / 0.51 | 3036 / 2585 | 0 / 0 | 0.00 / 0.00 |
| 1.27.5 B19 | 0.96 / 0.31 | 8.48 / 0.36 | 577 / 2878 | 8192 / 0 | 1.00 / 0.00 |
| 1.27.5 B20 | 1.76 / 0.67 | 9.18 / 5.67 | 622 / 669 | 8192 / 8256 | 1.00 / 2.00 |
| 1.27.5 B21 | 5.35 / 3.67 | 28.50 / 36.19 | 118 / 163 | 73728 / 73728 | 1.00 / 1.00 |
| 1.27.5 B22 | 0.41 / 0.42 | 0.68 / 0.73 | 2176 / 2148 | 0 / 0 | 0.00 / 0.00 |

### Steady collection and working set

The CPU estimates are milliseconds per 1,024 operations. Assist time
is part of GC CPU. Live and scannable heap are measured in MiB after
the checkpoint.

| Go and case | Auto GC | GC ms | Assist ms | Live | Scan |
|---|---|---|---|---|---|
| 1.26.12 B17 | 10 / 2 | 0.699 / 0.167 | 0.180 / 0.047 | 0.23 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.09 / 4.09 | 4.06 / 0.06 |
| 1.26.12 B19 | 2 / 0 | 0.161 / 0.000 | 0.050 / 0.000 | 0.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B20 | 2 / 2 | 0.175 / 0.170 | 0.051 / 0.050 | 1.22 / 0.23 | 0.06 / 0.06 |
| 1.26.12 B21 | 3 / 12 | 0.230 / 0.766 | 0.049 / 0.203 | 20.17 / 20.17 | 0.06 / 0.06 |
| 1.26.12 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.10 / 0.10 | 0.06 / 0.06 |
| 1.27.5 B17 | 10 / 2 | 0.720 / 0.171 | 0.209 / 0.050 | 0.23 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B18 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 4.08 / 4.08 | 4.06 / 0.06 |
| 1.27.5 B19 | 2 / 0 | 0.166 / 0.000 | 0.050 / 0.000 | 0.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B20 | 2 / 2 | 0.201 / 0.181 | 0.065 / 0.059 | 1.22 / 0.22 | 0.06 / 0.06 |
| 1.27.5 B21 | 3 / 12 | 0.224 / 0.830 | 0.045 / 0.210 | 20.16 / 20.16 | 0.06 / 0.06 |
| 1.27.5 B22 | 0 / 0 | 0.000 / 0.000 | 0.000 / 0.000 | 8.09 / 0.09 | 0.06 / 0.06 |

### Retention and peaks

All values are in MiB. Cold, burst and recovered values are live heap.
RSS and cgroup values are the cumulative peaks through recovery. B22 B
also held 8 MiB externally in every phase and released the full amount.

| Go and case | Cold | Burst | Recovered | RSS | Cgroup |
|---|---|---|---|---|---|
| 1.26.12 B17 | 0.23 / 0.23 | 0.35 / 0.35 | 0.23 / 0.23 | 7.64 / 7.36 | 8.06 / 7.69 |
| 1.26.12 B18 | 4.09 / 4.09 | 4.09 / 4.09 | 4.09 / 4.09 | 7.34 / 7.35 | 7.43 / 7.26 |
| 1.26.12 B19 | 0.22 / 0.23 | 0.22 / 0.22 | 0.22 / 0.23 | 7.25 / 6.71 | 7.74 / 7.23 |
| 1.26.12 B20 | 0.47 / 0.22 | 16.22 / 0.23 | 1.22 / 0.23 | 20.43 / 7.20 | 20.83 / 7.72 |
| 1.26.12 B21 | 20.17 / 20.17 | 20.28 / 20.28 | 20.17 / 20.17 | 43.55 / 29.77 | 43.82 / 30.28 |
| 1.26.12 B22 | 8.10 / 0.10 | 8.10 / 0.10 | 8.10 / 0.10 | 11.29 / 11.05 | 11.39 / 11.36 |
| 1.27.5 B17 | 0.23 / 0.22 | 0.34 / 0.34 | 0.23 / 0.23 | 9.89 / 7.96 | 9.92 / 8.22 |
| 1.27.5 B18 | 4.08 / 4.08 | 4.08 / 4.08 | 4.08 / 4.08 | 8.04 / 7.84 | 8.04 / 7.88 |
| 1.27.5 B19 | 0.22 / 0.22 | 0.22 / 0.22 | 0.22 / 0.22 | 7.85 / 7.52 | 8.33 / 7.74 |
| 1.27.5 B20 | 0.47 / 0.22 | 16.22 / 0.22 | 1.22 / 0.23 | 21.08 / 7.79 | 20.84 / 8.11 |
| 1.27.5 B21 | 20.16 / 20.16 | 20.28 / 20.28 | 20.16 / 20.16 | 44.01 / 30.34 | 44.12 / 30.51 |
| 1.27.5 B22 | 8.09 / 0.09 | 8.09 / 0.09 | 8.09 / 0.09 | 11.92 / 11.67 | 11.76 / 11.77 |

### Independent microbenchmarks

[Benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) compared ten
samples per side. The table retains its median times and relative confidence
intervals. Timing varied widely, especially when growing the slice.
Allocation counts were stable across all samples.

| Go and case | A ns/op | B ns/op | B/op A / B | Alloc/op A / B |
|---|---|---|---|---|
| 1.26.12 B17 | 2620 ± 51% | 1006 ± 6% | 32128 / 8192 | 8 / 1 |
| 1.27.5 B17 | 2445.5 ± 29% | 931.2 ± 16% | 32128 / 8192 | 8 / 1 |
| 1.26.12 B19 | 921.4 ± 10% | 291.4 ± 1% | 8192 / 0 | 1 / 0 |
| 1.27.5 B19 | 870.4 ± 4% | 294.4 ± 1% | 8192 / 0 | 1 / 0 |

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
from 401 to 87 µs and from 406 to 76 µs respectively. Ordinary traversal
throughput fell on both compilers. The [Go GC guide](https://go.dev/doc/gc-guide)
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

**B21 · MEM-09, MEM-10, MEM-13, MEM-14.** All six comparisons support
measuring the full workload. With tighter headroom in B21, median cgroup
peaks fell about 14 MiB while automatic cycles rose from three to twelve
during steady work. Throughput increased, yet p99 latency and GC CPU also
rose. A deployment should compare both against its objectives and restore
the previous setting on regression. The
[Go memory limit](https://pkg.go.dev/runtime/debug#SetMemoryLimit) is soft
and excludes storage such as direct mappings. These runs varied one limit
at fixed GOGC. They establish no general runtime setting.

**B22 · MEM-11, MEM-12, MEM-13.** One owner reserves one page-aligned
region of at most 8 MiB, rejects excess work and holds no Go pointers
inside the mapped bytes. The synchronous interface returns only checksums.
The control uses the same API with a Go byte slice. The adapter pairs
a successful mapping with `Munmap` and seals the owner against new access
before releasing. Unit tests inject allocation failure, interruption after
acquisition, a failed release followed by retry, repeated close and access
after close. The interrupt case returns a cancellation error synchronously.
There are no concurrent users to drain. A failed release remains charged
and inaccessible until a successful retry. The measured program propagates
a release error and fails the trial.

The mapping saved almost exactly its own size in reported Go live heap.
The container still needed about 11–12 MiB. This workload supplies no
compelling case for external allocation. Keep the adapter an isolated
experiment. Shipping one requires a separate review, a demonstrated
benefit or interoperability requirement and a combined memory budget.

## Limits and reproduction

Affinity constrained placement without exclusive CPU ownership. Other
work, sibling threads, frequency changes and kernel accounting can affect
results. A Go 1.26.12 B21 A run reached a 73.88 MiB cgroup peak in round
nine. The highest observed p99 was 3.54 ms during the first B17 A burst
on that compiler. Both observations are retained. An isolated repeat
with tracing is appropriate before attributing either to a compiler.
The sequential design, short windows and small synthetic inputs cannot
rank compiler versions, estimate rare production tails or certify a service.

The pilot informed two instrumentation changes. The final runs use the
current address space's RSS peak to avoid inheriting the container
launcher's peak, and synchronous allocation counters to reduce lag in
short windows. The archived records include only the final protocol. No
round was dropped from either final run.

Use Python 3.10 or newer, Linux amd64, Docker with cgroup v2 and two
available CPU IDs. Run from the checkout root. The pinned images must be
available locally or pullable. The first command checks both archived
runs offline and prints all four phases. The others generate fresh results
under `build/` without replacing the evidence.

```sh
python3 ci/memory.py --verify --tables
export GDCS_MEMORY_CPUS=8,10
python3 ci/memory.py 1.26.12 --release
python3 ci/memory.py 1.27.5 --release
```

Select different accessible CPUs on other machines. Without the environment
variable the first two allowed CPUs are selected. Omitting `--release`
runs one smoke pair per case. The `--out` option specifies an alternate
JSON destination. Each archived record contains source and binary digests,
container settings, test status, individual phase counters, output digests
and benchmark logs. Read the records in `evidence/memory/1.26.12.json`
and `evidence/memory/1.27.5.json` alongside the sources under
`tests/memory/testdata`. Source changes require a new calibration.

To repeat the statistical comparison with the same tool, install the
pinned version in a temporary directory. Installation requires access
to the Go module proxy or a populated module cache.

```sh
bin=$(mktemp -d)
tool=golang.org/x/perf/cmd/benchstat
rev=v0.0.0-20261209194708-331cfee220ce
GOBIN="$bin" go install "$tool@$rev"
python3 ci/memory.py --verify --benchstat "$bin/benchstat"
```
