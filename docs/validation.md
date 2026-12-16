<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Validation and experiment notes

## Findings and hypotheses

**Study for 2.0.0, reprinted in 2.0.1 · 16 December 2026 · Linux amd64**

**Finding.** Runtime tests rejected all four independently mutated contracts.
The static profile flagged one. It also found all 30 defects designed to
exercise the enabled analyzers. The two results answer different questions.
Calibration shows whether the installed tools recognize known patterns.
The contract study shows why a clean lint report leaves important behavior
unverified.

The draft failed before it could calibrate its tools. After correction, both
compilers passed the compatible study builds, their race tests and the
expected rejection cases. The experiments support the revised checks within
the tested scope. They cannot establish full conformity of an application.

### Hypotheses

1. The direct controls reject malformed inputs and accept conforming pairs.
2. The configured analyzers flag the specified defect patterns without unexplained findings in the corrected samples.
3. Both compilers accept the supported language combinations with stable, module-specific formatting.
4. Narrow restrictions distinguish disallowed constructs from ordinary Go alternatives.
5. A runtime contract test can catch a behavior that passes the static profile.
6. Tool or service failure prevents a successful conformity report.
7. An adopter can reconstruct the checking environment from the release bundles.

## Baseline

The original draft at commit `9f325c51ed40686a537d301ad04005cfeed67000` had
120 consistent rows in the register, 12 expected defective examples and
one passing sample. Its earlier validation used schema checks and simulated
tool responses. Running the unmodified self-test in each Docker image exposed
two distinct failures.

| Compiler | Expected result | Observed result |
|---|---|---|
| 1.26.12 | Explicit version rejection | Self-test exited 1 at the hardcoded 1.27.5 gate |
| 1.27.5 | Clean sample then 12 rejections | Revive failed to initialize the defer rule. Linter exit 7, self-test exit 1 |

The string argument `loop` had to be nested inside a list for the pinned
Revive implementation. A schema match did not establish that the analyzer
could initialize. The old run printed zero issues alongside the setup
failure. A finding count is meaningful only with the correct exit code.

### Changes driven by the audit

- **DEP-01 and FMT-01.** Replace the single compiler gate with a reviewed
  two-version lock. Choose layout by the owning module rather than the compiler
  used for compatibility testing. An actual alignment difference reproduced
  an otherwise spurious import-format finding.
- **IMP-03.** Test redundant imports separately from syntactic layout.
  Build goimports with each supported formatter toolchain.
- **RES-02.** Test the corrected Revive configuration on a deferred operation
  inside a loop and on its corrected counterpart.
- **CON-06.** Replace the example that launched one goroutine per job with
  bounded work. Verify blocked sends and cancellation separately from races.
- **DAT-06 and NET-04.** Record partial evidence from the off-by-one and
  destination checks. Neither establishes general slice safety or authorization.
- **GOV-02.** Requiring independent deviation approval is Mandatory. Permitting
  a deviation from the approval requirement would allow a reviewer to bypass
  the process itself. This is a governance judgment, independent of test results.

The register retains 120 IDs in 20 chapters. The new distribution is 16
Mandatory, 98 Required and 6 Advisory. Eight directives have direct checks,
55 have partial checks, 14 require execution evidence and 43 require review.
The 63 direct or partial mappings are not a count of fully automated rules.

## Methodology and reproduction

The unit of analysis is a specified behavior on a controlled input. A paired
case changes one condition wherever possible. Changes that remove an unused
import also keep the mutated program compilable. A negative control passes
only when its expected stage, status and relevant diagnostic are observed.
A missing tool, wrong version, timeout or unexpected failure cannot stand in
for a detected defect. Tests operate on temporary copies and create no
fixture commits.

### Environment

Docker Engine 29.10.2 ran Linux amd64 containers on a 24-CPU host. Each
calibration container had up to four CPUs, 5 GiB memory and 1,024 processes.
The repeated project runs used four CPUs, 3 GiB and 1,024 processes. Independent
cold containers ran concurrently with no network, dropped capabilities,
no new privileges and read-only source and database mounts. The unprivileged
test user wrote only to disposable storage. Image construction and live
adopter scans use networking separately.

The [Dockerfile](Dockerfile) pins the official Debian Trixie Go bases by
digest. The [tool lock](tools/toolchain.json) selects Go 1.26.12, Go 1.27.5,
golangci-lint 2.16.0, goimports v0.54.0 and govulncheck v1.11.0.
The linter binary itself was built with Go 1.27.4. Module tests used the
requested compiler with automatic toolchain substitution disabled.
EditorConfig Core Python was 0.17.1. The vulnerability archive from
[Go's database](https://vuln.go.dev/vulndb.zip) had a modification time
of 2026-12-11 21:51:05 UTC. Its SHA-256 is recorded in each evidence file.
A later download may differ. Compare the digest before reproducing a scan.

### Procedure

1. Extract the signed draft commit into an isolated working directory and
   run its original `python3 tools/test-profile.py` in both images. Retain
   the exit codes and output.
2. Validate the revised register, schema, exports, deviation checks and
   license metadata with `sh publishing/build.sh` after the setup described
   in the [adoption guide](README.md).
3. Run `sh ci/battery.sh 1.26.12 release` and repeat with 1.27.5. For a
   fixed database, set `GDCS_DB` to its absolute extracted directory.
   The script runs the profile, inventory checks, compiled excerpts,
   language probe, mutation comparison and project suite.
4. For the repeated trials, start fresh containers for each compiler and
   repeat each of the following groups three times. Run the profile self-test
   followed by `tests/profile/run.py`, run the project suite with
   `--release --conformity`, and run the version and contrast probes.
   Use the launch parameters above and `python3` for each script.
5. Compare expected and actual diagnostics by file and analyzer. Inspect
   the detailed code where specified, retain overlapping reports and reject
   extra findings. Compare mutation results by defect, without treating
   repeated runs as additional independent defects.
6. Use `python3 ci/evidence.py` to reconcile the logs, then
   `python3 ci/consumer.py` to reconstruct a fresh adopter checkout from
   the built archives and execute the GitLab scripts for both compilers.

## B01–B03 · Register and static checks

### B01 · Integrity

Seven register test methods passed. They check duplicate YAML keys, reserved
identifiers, export consistency, analyzer links and decision rules.
Negative inputs include 12 malformed register changes and 18 invalid
decisions. Expired approvals, self-approval and waivers of Mandatory
requirements are rejected. A review trigger still needs a person to decide
whether its event has occurred.

### B02 · Layout and source inventory

All 16 inventory and layout scenarios passed on each run. Cases covered
invalid UTF-8, BOM, NUL, CRLF, final line endings, empty files, brace layout,
spacing, indentation, generated files and symlinks. Control files preserved
significant spaces inside raw literals. Git attributes and EditorConfig
agreed on ordinary source and byte-sensitive testdata. A syntax error at
an opening brace blocked completion instead of being counted as a linter hit.

All 15 published Go excerpts matched each native formatter and compiled with
the surrounding definitions in the [excerpt harness](standard/examples.py).
The harness does not execute those excerpts. Fixture exclusion from the Git
inventory does not exclude an otherwise buildable ignored source from the Go
compiler. A malformed ignored input exposed this distinction during harness
development. Isolate such fixture data outside live packages.

### B03 · Analyzer calibration

Each run compiled 30 corrected controls and 30 defective counterparts.
All corrected cases passed. All 30 intended patterns produced the expected
primary finding. The 32 diagnostic records include two expected overlaps,
on the nil-map assignment and the bidirectional-text sample. All 27 enabled
linters were represented. A separate clean and redundant-import pair tested
goimports. The three calibration runs produced identical output within
each compiler group.

The observed hit rate for these designed patterns was 30/30, with 0/30
misses and 0/30 corrected controls flagged. This is a regression suite
designed around selected analyzer capabilities. It cannot estimate production
sensitivity, specificity or the prevalence of defects. The [source of the
paired cases](tools/test-profile.py) identifies the particular diagnostic
behind each claim.

## B04–B07 · Runtime contracts and safety

### B04 · Controlled mutations

The four small projects implement a bounded decimal parser, a command-line
writer, an HTTP request validator and a two-worker event filter. First test
and lint each clean project. Apply one edit, compile it, rerun analysis and
then execute its named regression test. Restore the clean source between
edits because two projects call the parser.

| Mutation | Static result | Runtime observation |
|---|---|---|
| Parse to 32 bits before narrowing to 16 | gosec G115 | TestCount rejected an invalid count |
| Accept a short write | No finding | TestCLI rejected the missing error |
| Remove the extra byte used to detect an oversized body | No finding | TestValidation detected the wrong read budget |
| Return a shared slice instead of a copy | No finding | TestLookup detected aliasing |

All four clean modules passed. Both compiler groups reproduced the same
outcomes three times. Static analysis flagged 1/4 and missed 3/4 known
behavioral defects. The targeted tests caught 4/4. The static check cannot
infer every ownership promise, I/O contract or protocol limit. The tests
were explicitly constructed to check those promises. Neither fraction
should be generalized to unrelated Go projects.

### B05 · Concurrency

A deliberately conflicting write produced the expected race detector
warning in every native trial. The corrected filter uses two workers, one
closing authority and cancellation-aware sends. Each release trial ran the
drain and cancellation tests 100 times with the race detector and a timeout.
All six trials completed. A detected race validates the positive control.
A clean run on the corrected path cannot establish race freedom
under other schedules or rule out deadlock.

### B06 · Fuzzing and input limits

Each native run started with nine seeds and used two fuzz workers for
60 seconds. The oracle checked an independent decimal grammar, the upper
bound 65535, canonical round-trip formatting and the required zero value and
error on rejection. Malformed Unicode, leading zeroes and overlong values
were among the boundary inputs. No counterexample appeared in the six
release trials. Execution counts include repeated inputs.

### B07 · Restricted constructs

The deliberately restricted file compiled without executing its functions.
The expected diagnostics occurred on the direct unsafe import, init,
panic, println and recover. Corresponding ordinary typed operations and
error returns passed. The test does not evaluate all reflection, native ABI,
assembly or containment-boundary designs. Those still require review.

## B08–B11 · Compatibility and enforcement

### B08 · Dependency and scanner controls

All eight controls passed. Manifest formatting and tidy drift produced findings.
An invalid module selection prevented completion. A broken ambient workspace
did not affect the isolated module. Activating a build tag exposed a panic,
with matching CTL-05 identifiers in JSON and SARIF. The native scanner reported
no reachable finding on the clean sample for the recorded database.
A fictitious local entry for a called standard-library symbol produced DEP-05.
An unavailable database produced incomplete status. The fabricated record
exists only in the temporary test database.

### B09 · Portability

Each native trial cross-built the four projects for linux/386, linux/arm64
and js/wasm with cgo disabled. All 18 cross-build commands succeeded.
These are compilation results. No 32-bit runtime, ARM64 device, browser host,
foreign ABI or big-endian runtime was exercised.

### B10 · Language and module matrix

| Compiler | Module | Expected and observed outcome |
|---|---|---|
| 1.26.12 | 1.26 | Four modules passed |
| 1.26.12 | 1.27 | Explicit minimum-version rejection |
| 1.27.5 | 1.26 | Four modules passed using 1.26 formatting |
| 1.27.5 | 1.27 | Four modules passed using 1.27 formatting |

Each accepted combination ran integrated workspace tests and separate native
checks. This yielded 36 isolated module passes across the six trials.
The library-version probe used bytes.Cut as a control. A call to bytes.CutLast
failed compilation on 1.26. With the 1.27 compiler and a 1.26 module it
compiled but the default go test vet pass rejected the newer API. A 1.27
module passed. The [Go 1.27 release notes](https://go.dev/doc/go1.27)
document the additional stdversion check and formatter alignment change.

### B11 · Enforcement integrity

All eight common controls and the additional 1.27 layout-difference check
passed. Wrong versions, a missing scanner and invalid configuration blocked
completion. Stale suppression, missing documentation and redundant imports
produced findings. A multiline return expression formatted by 1.26 was
changed by 1.27. The module-specific tools agreed on its original form.

Separate probes found two blind spots and one apparent false positive.
The configured checks missed a bare misspelled compiler directive and
an omitted variadic expansion on a slice of any. The SQL close checker
also flagged a directly returned statement-close result. Review these
contracts explicitly and record evidence before narrowly suppressing a
disputed report. These probes are outside the 30 calibration pairs.

## Measurements and provenance

| Compiler | Trial | Fuzz executions | Wall seconds | Peak child KiB |
|---|---|---|---|---|
| 1.26.12 | 1 | 6,752,835 | 154.366 | 453,928 |
| 1.26.12 | 2 | 6,789,400 | 154.958 | 436,112 |
| 1.26.12 | 3 | 6,785,630 | 155.192 | 437,920 |
| 1.27.5 | 1 | 5,519,353 | 172.200 | 467,836 |
| 1.27.5 | 2 | 5,660,603 | 172.252 | 475,440 |
| 1.27.5 | 3 | 5,770,593 | 172.747 | 444,952 |

The six project runs produced **37,278,414** fuzz executions, split between
20,327,865 and 16,950,549. Wall time covers the project runner including
compilation and cross builds. Peak memory is the largest child process
resident set reported by the OS, excluding aggregate container memory.
The newer compiler ran an additional accepted module matrix. Contention
and the different workloads preclude a compiler performance comparison.

The full project repetitions used the checker from `417ad43`. After
error reporting and the static controls changed at `0241cc6`, the final
checker passed three additional short trials per compiler and one complete
integrated release run per compiler. Those confirmation runs are excluded
from the table. The calibrated profile ran three times on the revised
checker. The records preserve the tested input hashes, status and nonempty
output lines. The integrated logs omit Docker build progress.

- [Go 1.26 draft](evidence/baseline-1.26.12.json) and [Go 1.27 draft](evidence/baseline-1.27.5.json)
- [Go 1.26 profile](evidence/profile-1.26.12.json) and [Go 1.27 profile](evidence/profile-1.27.5.json)
- [Go 1.26 projects](evidence/study-1.26.12.json) and [Go 1.27 projects](evidence/study-1.27.5.json)

## B12 · Distribution and release checks

The distribution check builds the standard and report from the same
source revision, checks the PDF text and bookmarks, validates the SPDX
3.0.1 inventory against its published schema and checks archive digests.
The Hugo build verifies internal links and one catalogue entry per directive.
Browser smoke tests exercised chapter selection and search at 390 and
1280 pixels. Both layouts opened the requested directive.

The GitLab template passed GitLab's draft-07 CI schema. The harness unpacked
the configuration, conformity and CI bundles into a temporary Git tree,
added the study parser and ran both matrix jobs through the actual shell
entry point. Both passed. No hosted GitLab runner or GitLab branch
protection was tested. GitHub Actions checks the pull request and main.
The first hosted reference job lacked pdftotext. The revised pipeline uses
a pinned Python PDF reader and requires the same checks on both hosts.

Immutable publication, release asset identity and build provenance must be
verified after upload. Use the commands in the adoption guide on a fresh
download. The [GitHub Actions history](https://github.com/FredericCJ/go-defensive-coding-standard/actions)
records the separate hosted results. A valid release attestation identifies
the distributed bytes. It provides no independent engineering review.

## Conclusions

The results support hypotheses 1–4 on the controlled corpus. Hypothesis 5
was demonstrated by the three behavioral defects missed by static analysis.
Hypothesis 6 held for the injected setup and service failures. Hypothesis 7
held for the clean Linux adopter exercise under the recorded dependencies.

Require real diagnostic calibration after tool upgrades. Preserve language
version boundaries and attach contract tests to behavior that generic
analysis cannot infer. Treat module isolation, whole-workspace behavior and
target execution as separate evidence. The study did not measure migration
costs in existing production repositories, guarantee complete vulnerability
detection or independently review the maintainer's own pipeline. Adopters
must supply their own project evidence and GOV-04 review.
