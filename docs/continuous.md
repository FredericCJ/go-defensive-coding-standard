<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Continuous service measurements

**B33 · 18 December 2026 JST · Linux amd64 · MEM-09 and MEM-10**

## Question and expectation

How does a bounded Go worker handle a sudden increase in message size and
concurrency, followed by ordinary traffic and shutdown? We expected a burst
to increase allocation traffic, collection activity and response time. We
expected the subsequent phase to return to a lower allocation rate per
request. A worker can finish draining before another collection occurs.
Its last reported live heap can still describe an earlier phase.

The paired B17–B22 experiments requested collections between phases to
isolate retention. B33 leaves the
collector in automatic operation from worker construction through close.
Its measurements test workload budgets. Forced collection counts must
remain zero.

## Method

One client sends distinct copies of deterministic frames through a buffered
channel. One worker calculates CRC-32 and returns a sequence number and
checksum. The client validates every reply in order. Latency spans the
copy, admission, worker, queueing and reply reception. As each response
arrives, the client submits another frame until it reaches the phase count.
The window limits outstanding requests and the two channels each hold at
most 32 elements. Drain submits the final 32 requests, closes input before
collecting their replies and waits for output closure. The test uses only
Go-managed buffers and has no external adapter ledger entries.

| Phase | Frames | KiB per frame | Window | Timing includes |
|---|---:|---:|---:|---|
| Startup | 32 | 4 | 8 | Worker construction and initial traffic |
| Steady | 4,096 | 4 | 8 | 16 MiB of frame copies |
| Burst | 4,096 | 32 | 32 | 128 MiB of frame copies |
| Recovery | 4,096 | 4 | 8 | 16 MiB of frame copies |
| Drain | 32 | 4 | 32 | Final transfers and stream closure |

Each build used its pinned Go image, a Go 1.26.0 language module, no network,
a read-only source mount, formatting checks, vet and a separate race test.
The measured binary was built without race instrumentation. Each toolchain
then ran ten fresh containers in sequence on an Intel Core i9-12900K,
Docker 29.10.2 and Linux 7.0.0-48-generic. Both sets used CPUs 12 and 14,
a two-CPU quota, GOMAXPROCS=2, GOGC=100, GOMEMLIMIT=160MiB, a 256 MiB memory
ceiling, no swap and 128 tasks maximum. The containers dropped all
capabilities and used read-only filesystems and an unprivileged user.
CPU affinity did not reserve exclusive access.

## Acceptance and calculations

Before collection we fixed the same broad stall and process limits used in
B17–B22. Every measured steady, burst and recovery phase must sustain at
least 500 requests/s and a p99 upper bound no greater than 25 ms. Both
RSS and cgroup peaks must stay within 224 MiB throughout all five phases.
The trial fails on missing, reordered or corrupt responses, memory ceiling
events or a failed launch. No median can hide a failed individual limit.

For throughput divide completed replies by elapsed seconds for the phase.
Each latency histogram records disjoint buckets with inclusive upper
bounds in nanoseconds at powers of two. Accumulate counts to rank 4,056
of 4,096 for p99. This is a conservative bucket bound. Startup and drain
supply only 32 replies apiece, so no service percentile claim uses those
phases. Phase timing includes preparation of the source frame and expected
checksum, reply validation and histogram construction. The per-request
timers exclude phase setup.

At phase boundaries [Go allocator counters](https://pkg.go.dev/runtime#ReadMemStats)
supply allocation deltas and runtime bytes from Sys less HeapReleased.
[Runtime metrics](https://pkg.go.dev/runtime/metrics) supply live heap at the
previous collection, scannable heap, GC CPU and collection counts. These
short samples include instrumentation effects. Counters may advance between
reads. A zero live value before the first collection provides no retention
estimate. [Linux process status](https://man7.org/linux/man-pages/man5/proc_pid_status.5.html)
gives approximate current and high-water RSS. The [cgroup v2 memory controller](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html)
accounts for the container and its descendants. Keep the measures separate
because their accounting scopes overlap. The last memory sample follows
worker shutdown and precedes JSON output and process exit.

## Results and interpretation

All 20 launches completed. The worker returned 123,520 verified responses
per compiler and 247,040 in total. Each column in the next table uses the
least favorable observation for that specific limit across all ten trials
of that compiler. The maxima need not come from the same container.

| Go | Highest p99 bound (ms) | Lowest requests/s | Highest RSS (MiB) | Highest cgroup charge (MiB) |
|---|---:|---:|---:|---:|
| 1.26.12 | 4.194304 | 67,371 | 46.363 | 46.289 |
| 1.27.5 | 8.388608 | 59,498 | 23.652 | 23.289 |

The highest p99 bound and lowest throughput coincided during the burst
in launch ten on Go 1.26.12 and launch five on Go 1.27.5. Those bounds
were eight and sixteen times their respective burst medians. Both stayed
within the 25 ms budget.

The following medians describe the ten trial observations in each row.
For an even number of trials, we average the central two observations.
Consequently a median can lie between bucket boundaries or GC counts.
Each latency cell summarizes ten separate percentile bounds.

| Go | Phase | Allocated B/request | p99 bound (µs) | Requests/s | GC cycles | GC CPU (ms) |
|---|---|---:|---:|---:|---:|---:|
| 1.26.12 | Steady | 4,097.8 | 98.304 | 1,017,221 | 4 | 0.447 |
| 1.26.12 | Burst | 32,776.9 | 524.288 | 236,900 | 39 | 3.675 |
| 1.26.12 | Recovery | 4,097.1 | 65.536 | 1,390,639 | 5 | 0.429 |
| 1.27.5 | Steady | 4,097.7 | 98.304 | 989,855 | 4 | 0.503 |
| 1.27.5 | Burst | 32,776.2 | 524.288 | 274,158 | 44.5 | 3.953 |
| 1.27.5 | Recovery | 4,097.1 | 131.072 | 1,241,590 | 5 | 0.541 |

The burst increased bytes allocated per request by about eight times.
Median collection activity and the latency bound increased on both
compilers. During recovery, allocation per request returned close to its
steady value. The median steady p99 bound was 98.304 µs on both
compilers. In recovery it fell to 65.536 µs on Go 1.26.12 and rose to
131.072 µs on Go 1.27.5. Message size and window changed together, so their
individual effects cannot be separated.

### Shutdown and peak accounting

Each cell counts launches out of ten. The first two columns count a GC
cycle during drain and identical recovery and drain live-heap readings.
The last two count launches with at least one decrease between successive
high-water samples.

| Go | GC in drain | Same live reading | RSS peak fell | Cgroup peak fell |
|---|---|---|---|---|
| 1.26.12 | 0 | 10 | 1 | 0 |
| 1.27.5 | 0 | 10 | 1 | 0 |

In all 20 launches, the live heap at close exactly matched the recovery
reading. None recorded a GC cycle during the timed drain. A close-time live
heap alone cannot establish whether shutdown released the application’s
resources. Check worker exit, ownership and allocator balances directly.
A separate post-collection experiment can then investigate retention.

One run on each compiler showed a decrease in the sampled process RSS
high-water mark. Neither compiler showed a decrease in the cgroup peak.
We keep the largest observation across all five phases. Relying solely
on a final sample could understate the process maximum.

The offline verifier checks the per-launch digest, source and binary
identifiers, launch and container uniqueness, runtime configuration,
phase counts, allocation volumes, histograms and limits. Eight mutations
per compiler were rejected. They duplicate
a container or launch ID, change a binary, remove a peak, breach a single
latency or throughput objective, omit recovery or alter a previously hashed
measurement. For the first seven, the verifier recomputes the synthetic
record digest before testing the underlying policy.

## Limits and reproduction

This single-client calibration omits network and storage delays. Its
arrival rate depends on replies, so it cannot measure the queue that
would accumulate if demand continued during a stall. Its
phases last milliseconds. Timing, frequency scaling and competing work can
change the results. The measurements cannot rank compiler performance,
establish a production tail objective or serve as independently authenticated
runner evidence. The standalone trial records exercise the same phase
calculator as the conformity checker. They contain no trusted-runner
signature or independent review.

Build the maintainer CLI from the repository root. The first check
validates both archived studies, including the negative controls, and
compares their tables with the observations. It runs offline after the
Go dependencies are available.

```sh
go build -o build/bin/gdcsdev ./cmd/gdcsdev
build/bin/gdcsdev tables --check
```

For a fresh calibration use a disposable checkout on Linux amd64 with
Docker and cgroup v2. Select two available CPUs on the same machine.
The measured worker uses only the Go standard library. The release
commands replace the records under `evidence/continuous/`. Run both
compiler trials before regenerating the tables.

```sh
export GDCS_MEMORY_CPUS=12,14
build/bin/gdcsdev continuous 1.26.12 --release
build/bin/gdcsdev continuous 1.27.5 --release
build/bin/gdcsdev tables
```

Omit `--release` for one smoke trial per toolchain under
`build/continuous/`. Each collection validates its own data. The records
identify the compiler image, source and executable hashes, machine
configuration, input digest, UTC launch times and container identifiers.
They retain the raw counters and histograms for independent analysis.
