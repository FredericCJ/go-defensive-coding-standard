<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# What changed when the checker moved to Go?

The study compared the v3.1.0 Python checker with the staged Go kit
on one passing decimal parser. The measured executables match the v4.0.0
release by SHA-256. The timings, allocation counts and image sizes below
come from the original migration study. We expected
less startup work for layout checks and a smaller effect for native checks
because both drivers run the same compiler, linter, tests, race detector
and scanner.
An exit failure, incomplete report or changed normalized result invalidates
the comparison.

## Results

Each arrow runs from 3.1.0 to the kit. Values are medians of six warm
invocations. Paired elapsed change is the median of the six percentages
computed within rounds. Wins count rounds with lower kit elapsed time.
A negative percentage means less time.

| Go | Mode | Wall ms | Paired change | Wins | CPU ms | Peak RSS MiB |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1.26.12 | layout | 54.93 → 21.37 | -65.38% | 6/6 | 56.64 → 24.19 | 20.99 → 19.94 |
| 1.26.12 | native | 2,170.45 → 2,150.53 | -1.04% | 4/6 | 2,203.29 → 2,211.89 | 232.63 → 229.99 |
| 1.27.5 | layout | 54.45 → 20.96 | -59.95% | 6/6 | 56.05 → 23.98 | 20.74 → 20.34 |
| 1.27.5 | native | 2,159.88 → 2,135.84 | -1.00% | 5/6 | 2,258.53 → 2,223.05 | 246.54 → 243.08 |

All 56 timed invocations passed. For each compiler and mode the normalized
reports had the same digest across both implementations and all rounds.
Native wall times spanned 2.158–2.210 s → 2.136–2.214 s on 1.26.12
and 2.157–2.254 s → 2.114–2.236 s on 1.27.5.
First native runs, excluded from the medians, took 11.77 → 11.75 s on 1.26.12
and 12.10 → 12.52 s on 1.27.5.
One first run per executable and compiler gives little information about
cold start variability.

## Allocations and distribution cost

We measured changes in Go's `Mallocs` and `TotalAlloc` around six separate
calls per mode and target compiler to the same checker API in fresh
Go 1.27.5 processes with warm tool caches. The medians include report
creation and exclude process startup and child heaps. We lack comparable
Python allocation data.

| Go | Mode | Allocated objects | Allocated bytes |
| --- | --- | ---: | ---: |
| 1.26.12 | layout | 1,319.5 | 447,144 |
| 1.26.12 | native | 4,455.5 | 1,091,096 |
| 1.27.5 | layout | 1,307.0 | 445,320 |
| 1.27.5 | native | 4,444.5 | 1,089,676 |

The kit's checker and analyzer occupy 7,008,018 and
10,285,047 bytes. The reference uses a 19,007-byte
entry script, a 6,832,784-byte interpreter and a 10,284,948-byte analyzer,
plus Python modules and runtime libraries.

| Go | 3.1.0 image bytes | Kit image bytes | Change |
| --- | ---: | ---: | ---: |
| 1.26.12 | 1,438,777,842 | 1,450,367,067 | +0.81% |
| 1.27.5 | 1,455,892,479 | 1,467,481,724 | +0.80% |

These are Docker image inspection sizes before accounting for shared
layers or transfer compression. The 3.1.0 image loads its scripts from
a mounted reference tree. The kit image includes both binaries and the
policy data.

## Procedure and scope

1. Verify the v3.1.0 annotated tag and commit against the project's SSH
   signers. Export only the checker and its imports, tool lock, lint policy
   and `count` module from the pinned commit to a temporary archive.
2. Use the legacy reference images and build each candidate from the
   staged kit. Check the installed driver and analyzer against their staged
   SHA-256s. Match the compiler, Go 1.26 formatter and imports tool, linter
   and scanner byte for byte within each compiler comparison.
3. Give each edition a separate unprivileged Linux amd64 container on the
   shared Core i9-12900K host. Disable networking and swap, drop all
   capabilities, use a read-only root, a 2 GiB temporary filesystem, four
   CPUs, 4 GiB of memory and a 512-task limit. Mount the same offline scanner
   snapshot and check its digest again after measurement.
4. Initialize identical disposable Git indexes containing the two parser
   source files, their Go 1.26 module and the released lint configuration.
   Run the native checker first, then layout only. Exclude round zero of
   each mode as warm-up. Alternate which implementation runs first and
   execute one command at a time. Keep each container's tool cache.
5. Time process start through exit inside the container, excluding Docker
   setup and comparison. Record user plus system CPU and Linux
   `ru_maxrss` for the waited process, converted from KiB to bytes. The
   peak reflects the largest observed process in the invocation, including
   children it waited for. Simultaneous processes can use more memory in
   total. The supervisor’s resident pages at fork can set a floor for the
   peak of a small process, especially in layout mode.
6. Require a passing summary in the requested mode and the four native
   lint and boundary reports when applicable. Decode the JSON and SARIF,
   remove only the summary timestamps and hash the JSON re-encoded with
   sorted object keys and filenames. Compare these digests before
   accepting the timings.

## Interpretation

The layout checks finished sooner on this fixture.
The overlapping native time ranges and shared hardware limit conclusions
about an end-to-end speedup. This is a single passing package, with no
third-party dependencies or signed evidence evaluation. These results
cannot predict time on large modules, establish security coverage or
certify conformity.

## Reproduction

Check out the signed v4.0.0-rc.1 tag in a disposable full clone. Use the
signed v3.1.0 tag for the baseline and build the two local reference images
`gdcs-reference:1.26.12` and `gdcs-reference:1.27.5` from that edition.
Use a trusted extracted vulnerability database. Build `gdcsdev` statically
with Go 1.27.5 for Linux amd64 and run `gdcsdev kit`. Set `GDCS_DB` to the
absolute snapshot directory and run `gdcsdev benchmark` at the repository
root. Docker builds may need network access to populate their cache.
The study runs separately from ordinary CI.

The [raw record](../evidence/migration/comparison.json) includes the source
archive digest, image IDs, binary digests, database digest, samples in
execution order and per-call allocation counters. The measured checker
has SHA-256 `9226c232e6f2149206b8a131862ca8d38141ddce4fd4aa633806790760e2631d` and
its analyzer has SHA-256 `ece2dce0d41d8afbb148d1b10479a91ce788df701cac7bd02078d806d5863f5a`.
Rerun the comparison for a changed binary or snapshot.

## Signed command-line check

This separate integration test used the Go kit above and the full signed
[cutover checkout](https://github.com/FredericCJ/go-defensive-coding-standard/commit/2ecd3175b60edffef824b8ed0858230e2c835bd7).
The measurement subject was the staged `gdcs` executable. The test exercised
the CLI and the two repository modules with the repository manifest.
The packet, owner, reviewer and approval were synthetic. They establish
no real review, workload or conformity decision.

1. Clone the complete revision, including the index. Build the image from
   the external kit. Mount the project, trusted module cache, vulnerability
   database, subject, policy and proof directory read-only. Use the
   [native assessment command](conformity.md) with a fresh output per run.
   Bind no signing key to the container.
2. Use a test-only reviewer key and a distinct test owner. Request the
   assessment with an empty proof directory. Keep the resulting context.
3. Assemble a version 4 test packet with that context, one marked synthetic
   attachment, 148 applicable decision entries and five requirement traces
   covering both modules. No workloads or adapters apply. Sign the exact
   packet bytes outside the container with the ephemeral reviewer key.
4. Repeat the job. Check its summary, decision report and security gaps.
   Append a newline to the packet and repeat without signing it again.
   The JSON value remains the same. Its signed bytes have changed.

| Compiler | Empty proof | Synthetic packet | One extra newline | External gaps on the accepted path |
|---|---|---|---|---|
| 1.26.12 | Exit 2, context | Exit 0 | Exit 2, invalid signature | 31 missing |
| 1.27.5 | Exit 2, context | Exit 0 | Exit 2, invalid signature | 31 missing |

The CLI checked 24 OSPS and seven SLSA entries because this manifest omits
the service profile. The battery's independent API fixture activates service
controls and ten workload trials. That fixture exercises a different scope.
