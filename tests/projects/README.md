<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Workspace experiments

The four small modules under `testdata/` form one workspace. Each test copies
the files to an isolated temporary directory. This puts the study code inside
the profile's source inventory, without treating the standard's own repository
as a consumer project. No third-party Go modules or network services are needed.

## Run

Build the reference images from the repository root. For offline conformity
checks, set `DB` to the **absolute** path of an unpacked Go vulnerability
database containing `index/db.json` and `ID/`. Record the database digest and
modification date alongside the output.

```sh
set -eu
for version in 1.26.12 1.27.5; do
    docker build --build-arg GO_VERSION="$version" -t "gdcs:$version" .
    docker run --rm --network none --cpus=4 --memory=3g --pids-limit=1024 \
        -v "$PWD:/src:ro" -v "${DB:?set DB}:/db:ro" -e GOVULNDB=file:///db \
        "gdcs:$version" python3 tests/projects/run.py --release --conformity
done
```

Without `--release`, the runner uses five stress repetitions and a 1,000-input
fuzz budget. Without `--conformity`, it omits the isolated module profile and
restricted-call lint test. In that mode the script also works in the matching
official Go Debian Trixie container with Python 3, a writable home, and the
repository mounted at `/src` as the working directory.

## Controls and expected observations

| Trial | Positive control | Rejection control | Directives |
|---|---|---|---|
| B04 decimal count | 0 and 65535 accepted | Widen parsing to 32 bits before narrowing and observe acceptance of 65536 | NUM-02, ERR-03 |
| B04 command output | 258 emits bytes 01 02 in order | Ignore a one-byte short write without error | RES-04, CTL-06, INP-04 |
| B04 event fields | Nil maps, typed nils, malformed values and oversized payloads rejected, non-nil empty values accepted | Reuse the caller's slice and observe a subsequent mutation | ERR-02, DAT-03, DAT-06 |
| B05 workers | Deliver 100 distinct events, then close and cancel idle or saturated workers twice | Race two unsynchronized increments under the race detector | CON-01, CON-03, CON-04, CON-06, CTX-05 |
| B06 HTTP handler | Read at most six bytes with unknown content length, reject partial input with an error | Remove the extra length probe and observe truncated input accepted | RES-06, INP-01, INP-02 |
| B06 fuzz | Compare accepted counts with an independent ASCII grammar, lexicographic maximum and decimal round trip | Invalid strings must yield zero and the documented sentinel | TST-03 |
| B07 restricted constructs | Clean filter uses typed checks, ordinary functions and explicit errors | Compile a temporary file containing `unsafe`, `init`, `panic`, `println` and `recover` and require five matching diagnostic locations | SYS-01, API-03, CTL-05, CTL-06 |
| B09 target builds | Build for linux/386, linux/arm64 and js/wasm with cgo disabled | Build failure stops the run | SYS-04, SYS-06 |
| B10 adoption | Test the workspace, then run the profile separately for all four modules | Go 1.26 must reject a Go 1.27 workspace with toolchain switching disabled | DEP-01, DEP-03, TST-01 |

Each deliberate change is applied to a scratch copy and reversed before the
next trial. The runner checks both the return code and the expected failure
message. A setup error cannot satisfy an expected rejection.

The full run executes each worker test 100 times with the race detector.
`testing/synctest` establishes that a producer or worker is blocked before
cancellation. This avoids time-dependent sleeps. Two fuzz workers start from
nine seeds and run for 60 seconds. Fuzz counts and resource use can vary.
Only the matching compiler and language version run stress, mutation, fuzz
and cross-build trials. Go 1.27 also runs the Go 1.26 workspace tests,
race tests and optional per-module profile.

The HTTP trial calls the handler in process. It cannot establish production
TLS or network timeout behavior. Cross-builds establish compilation only.
A successful run covers the executed inputs and schedules. The small
projects are deliberately constructed and cannot estimate the prevalence
of defects in unrelated codebases. Elapsed time uses a monotonic clock.
On Linux, the reported RSS is the largest completed child process's peak
resident set in KiB. Container-wide peak memory is unmeasured.

## B10 standard library compatibility probe

Run `python3 tests/projects/versions.py` in each reference container. This
separate trial uses an isolated module with no test functions to distinguish
the compiler's checks from the vet checks performed by `go test`.

Both compilers accept `bytes.Cut` in a Go 1.26 module. Switching only the
function to `bytes.CutLast` introduces a Go 1.27 dependency. Go 1.26 must
reject the undefined symbol. Go 1.27 can compile it, yet the default
`go test` must flag the version mismatch via
[`stdversion`](https://go.dev/doc/go1.27). A Go 1.27 module is the final
positive control. This contrast explains why building successfully on the
newer compiler cannot establish compatibility with the declared minimum.

## Comparing static and runtime detection

Run `python3 tests/projects/contrast.py` in each reference container. The
experiment asks whether the configured linters and the program's tests
catch the same mistakes. For every clean package, the runner checks for
zero lint findings, introduces exactly one behavioral defect, compiles the
package and captures the linter's JSON diagnostics. It then runs the named
regression test, requires the expected failure and restores the source.

| Intervention | Static finding | Runtime observation |
|---|---|---|
| Allow 32-bit parsing before narrowing to 16 bits | gosec G115 | `TestCount` rejects the result for 65536 |
| Test for too many bytes written, ignoring short writes | None | `TestCLI` catches the false success |
| Remove the extra byte from the read budget | None | `TestValidation` detects that a six-byte count can pass as five bytes |
| Return the underlying event slice directly | None | `TestLookup` observes a later mutation of the caller's data |

These results were identical across three isolated trials per compiler on
Go 1.26.12 and 1.27.5 with golangci-lint 2.16.0.

The count experiment gives the analyzer a conversion it can reason about.
The remaining defects require knowledge of the output contract, input
bound or ownership convention. Each had a clean static run. Runtime tests
caught all four because they checked effects at those boundaries.

These four intentionally selected faults illustrate a coverage gap. They
cannot estimate the detection rate for a population of Go defects.
