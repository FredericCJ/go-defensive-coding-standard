<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Validation and experiment notes

**GDCS 5.0.0-rc.4 · 19 December 2026 JST · Linux amd64**

## Findings and hypotheses

An assessment can establish a failure while evidence remains incomplete.
The v5 fixture recorded a missed workload budget and a gap in the same
decision. A separate release check asks whether evidence covers every
planned variant. Neither result can establish deployed behavior by itself.

The memory study illustrates why the measured property matters. Keeping
small views saved a copy but retained about 16 MiB more live storage in
a burst. Changing the node layout reduced scanning while slowing traversal.

We tested six hypotheses.

1. Preserving v2 identifiers and formatter selection would let existing modules adopt the new checks.
2. Source checks and behavioral tests would catch different classes of faults.
3. Allocation, retention, scanning and process memory could move independently.
4. A release assessment would reject incomplete or inconsistent evidence even when compilation succeeded.
5. State assertions would detect incorrect ordering, handoff and publication even where ordinary Go types allow the operation.
6. Uninterrupted trials would make it possible to observe natural GC separately from the forced retention checkpoints.

The study covers synthetic projects, this repository and controlled defects.
Independent adopter pilots and GOV-04 review remain outstanding. No hosted
GitLab pipeline, live identity provider or production workload supplied
evidence. The v2 study remains in `docs/validation-v2.md` and `evidence/v2.0.1/`.

## Methodology and reproduction

Use a clean checkout of the candidate, Linux amd64, Docker with cgroup v2
and the Dockerfile image digests. Each compiler runs 11 isolated test groups
in one battery with four CPU equivalents,
5 GiB of memory, a 1,024-process ceiling, no network and a read-only source
mount. The memory trials use two CPUs, 256 MiB and 128 processes.
We mounted a read-only Go vulnerability database last modified
`2026-12-16T21:59:06Z`. Its archive SHA-256 is
`2a891a181d0cb0ea969c1c53e0f463eff366aafff51e0fad5972f3f2abab6b53`.
A future database can change the result. Historical records preserve its
digest and the tested files. The database is supplied separately.

Build the kit as in the README. Use a disposable checkout. The recorder
writes replacement measurements, so retain the published logs for comparison.
Use only a trusted database archive. Verify the new results and update the
reported counts before publishing another edition.

```sh
export GDCS_DB_ZIP=/data/vulndb.zip
export GDCS_MEMORY_CPUS=12,14
gdcsdev generate --check
gdcsdev lineage --check
GDCS_CPUSET=8-11 gdcsdev battery 1.26.12 --release
GDCS_CPUSET=12-15 gdcsdev battery 1.27.5 --release
gdcsdev verify-study
gdcsdev verify-memory
gdcsdev tables --check
```

## B01–B03 · Integrity, layout and analyzer calibration

We expected the published register, its schema, generated views and decision
eligibility to agree. B01 checks identifier preservation, duplicate keys,
future revisions, illegal waivers, missing checks and stale decisions.
B02 independently checks source bytes, generated code, excluded fixtures,
metadata, symlinks and canonical formatting. All 16 published Go example
chapters formatted and compiled on both versions. B03 paired 30 seeded
defects with corrected controls per compiler. All intended patterns fired
and all corrected controls passed. The fixtures exercise selected patterns
under the pinned configuration. They cannot estimate recall in the field.

### Worked examples in v5.0.0-rc.4

We expected the same examples to appear in both publications, with the
same line numbers, emphasis and source text. We compared the printed and
web entries against the register and the 165 pairs of source excerpts.
The PDF expands tabs at eight-column stops. The website preserves the
source characters when copying. The chapter examples above remain a
separate compilation check.

The [example ledger](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/assets/example-checks.json)
records the expected checks and source digests for every pair. The
illustrations group runs inside each reference image.
The Go build runs in a temporary module. Only selected deterministic cases
execute. The other records illustrate configuration and review decisions.

| Check | Expected and observed on each compiler |
|---|---|
| 119 Go pairs | 236 excerpts compiled. The two brace placement errors produced their expected diagnostics. |
| 52 behavior tests | Each contrast distinguished the defect from the correction on the same input. |
| 46 other pairs | The publication checks inspected all 92 excerpts. Structured formats received syntax checks. |

INP-03 now tests an exact 64-byte body and rejects an extra byte, null,
two values and malformed trailing data. A separate RES-05 unit test
compiles the published helper with a simulated database driver and a real
one-connection pool. Normal completion, a pending second set, late
iteration failure and close failure all left the slot reusable. The
helper discards later sets by contract. Test actual driver behavior separately.

## B04–B11 · Contracts, concurrency, input and portability

The study uses a decimal wire parser, a CLI, a concurrent lookup pipeline
and a bounded service. We independently widened a conversion, weakened a
short-write check, changed a read budget and retained an input alias.
Only the conversion produced a lint finding. Each relevant contract test
rejected its mutation. A deliberately racy fixture triggered the race
detector. Corrected code completed 100 repetitions of cancellation and
drain tests per native toolchain. Restricted constructs, including direct
unsafe use and panic, produced the expected diagnostics.

The native parser fuzz target ran for 60 seconds with two workers per
compiler. The counts below are from one final release-mode run per compiler.
They describe execution volume. They provide no independent coverage estimate.

| Compiler | Fuzz executions | Compatible module language versions |
|---|---:|---|
| 1.26.12 | 8,873,907 | 1.26 |
| 1.27.5 | 8,451,942 | 1.26 and 1.27 |

The release runs shared a host. We assigned logical CPUs 8–11
to Go 1.26.12 and CPUs 12–15 to Go 1.27.5. Different workloads and
concurrent activity preclude speed comparisons from these counts.

An additional mixed-module check used a Go 1.26 library, a 1.27-only
generic method, a fallback and a nested 1.27 tool. Both modules appeared
in the inventory. Go 1.26.12 passed the selected library and rejected the
whole job as incompatible. Go 1.27.5 passed both modules. The library used
the 1.26.12 formatter except for the file requiring 1.27. The four-module workspaces
passed ordinary and race-enabled tests. The study cross-built linux/386,
linux/arm64 and js/wasm. Those binaries were not executed. The eight
B08 controls covered dependency state, build tags and scanner outcomes.
B11 verified failure reporting for broken configuration, missing tools,
incorrect pins, stale suppression and formatting drift. No successful
scan of this small corpus can establish the absence of vulnerabilities.

## B12 · Distribution

The consumer test installs the configuration, conformity and CI archives
together outside the count module's checkout. It validates both templates
and runs the GitLab jobs locally in Docker. Each must report one passing
module and 284 missing external assessments. We used no hosted GitLab runner.
The consumer also extracts the classroom archive separately and compares
every lesson and the catalogue with the source tree.

The build includes eight archives, three PDFs, two Linux amd64 binaries,
a SHA-256 manifest and an SPDX 3.0.1 inventory. The inventory reconciles
the pinned module graph and the dependencies linked into each executable.
The release job reserves signing and immutable publication for a tagged
build. A PR preview has no release attestation.

### Checker migration · historical v4 measurements

The [v4 study](https://fredericcj.github.io/go-defensive-coding-standard/v4.0.0/migration-study/)
compared the v3.1.0 Python checker with the original Go kit on a small
count module. Each compiler ran one initial and six warm pairs per mode.
All 56 invocations passed. The table gives the warm medians. **No v5 timing
comparison was performed.**

| Compiler | Layout wall time, median | Native wall time, median | Image size change |
|---|---|---|---|
| 1.26.12 | 54.93 → 21.37 ms | 2.170 → 2.151 s | +0.81% |
| 1.27.5 | 54.45 → 20.96 ms | 2.160 → 2.136 s | +0.80% |

The arrows run from v3.1.0 to v4.0.0. Native ranges overlapped. New
report fields and additional checks change the work performed in v5.

### Reporting checks for v5

The generated-file probes put package-like text inside a preamble and
a marker after a package clause. The import filter now uses the parsed
marker rule used by the typed checker. Layout still includes generated Go.
Four real diagnostics agreed across JSON and SARIF on a filename with
spaces and a literal percent sign. Reordering passed. Substituting a path
or repeating one result in place of another failed. The pinned SARIF
exporter gives start coordinates only. Retain both raw reports.

A failed test yielded a TST-01 finding. A skipped test remained visible
in the ordinary job and blocks full assessment. An interrupted stream
cannot establish success. These checks distinguish some causes of failure.
A bare nonzero exit cannot identify an assertion.

The project checks its own two implementation modules. The fixture gate
enumerates eight modules and checks expected diagnostics exactly. The
continuous driver belongs to both scopes. The [self-assessment](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/self-assessment/)
selects 148 directives, including 137 non-advisory ones. Independent
GOV-04 review remains open.

## B13 · Engineering comparison

We expected a disposition for every provision and a migration decision for
every v2 ID. The inventory contains 143 BARR-C lettered provisions,
99 CERT C rules and 223 MISRA C:2025 identifiers. The comparison records
53 direct relationships, 238 adaptations, 66 boundary cases and 108
inapplicable entries, including the inactive identifier. Each of the 18
published gaps and six further audit findings now has a Go disposition.
Eight malformed inventory controls were rejected. The 165 identifiers
remain stable across the v4 to v5 transition. Review the current wording
and applicability before carrying a decision forward.

The authorized AI-assisted comparison matched body and summary identifiers
in the licensed edition. The [v5 review](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/lineage/)
rechecked 49 relationships for RC1. The RC3 review covered the 34 source
entries linked to 18 of the 27 changed directives. Public
validation can check the inventory and recorded digest. Reproducing the
private comparison requires the licensed text. These engineering analogies
grant no certification or automatic waiver.

## B14–B22 · Security and memory

Use the [security study](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/security/) and [memory measurements](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/memory/)
for the procedures, paired observations and directive-level conclusions.
Each compiler passed 36 race-enabled security cases and five register tests.
Ten interleaved pairs per workload yielded 960 phase observations and
40 microbenchmark invocations across both compilers, each measuring two variants. Shared hardware
and synthetic work limit generalization.

## B23–B24 · Assessment and adoption

We expected incomplete evidence to prevent a successful decision.
The conformity group ran 166 checks per compiler. These covered manifest errors, invalid approvals,
missing decisions, changed revisions or attachments, mismatched raw trials,
budget breaches, a valid Required deviation, independent security gaps,
Go package boundaries and adoption. The analyzer identified aliased GC
and memory-mapping references, accepted declared packages and ignored a
same-named local function. The boundary tests verify package references.
The safety of the implementation still requires review.

For the signed packet test, the battery calls the assessment API with
the example manifest, synthetic subject hashes, 162 review decisions,
ten synthetic trials and separate ephemeral reviewer and runner keys.
Both compilers accepted the valid packet, rejected tampered evidence
and detected the hard latency breach. All 284 external controls remained
missing. This verifies evidence handling without conferring approval.

The v5 cases challenge duplicate trace links, an integer evidence ID and
malformed deviation details. Workload controls change the phase duration
and account for planned launches. One case combined a hard failure with
insufficient observations. The finding survived and the decision remained
incomplete. These controls cannot detect a launch hidden from every record
or prove that a human verified the meaning of a trace link.

## B25–B31 · Program behavior and boundaries

We expected the checker to distinguish object identity from spelling and
the tests to reject changes in behavior even where compilation succeeds.
The analyzer and rc2 groups run inside the isolated battery above.
Use a clean working directory for each job. The contract runner checks
fixture formatting and executes race-enabled controls. It then changes
17 independent test cases in a temporary module and runs the suite again.
Each changed case must fail with its own expected diagnostic. The other
four must still pass. A compilation failure, panic, skipped case or race
report fails the experiment.

| Battery | Observation on each compiler | Limit |
|---|---|---|
| B25 | The analyzer identified four implicit octal forms. A delayed snapshot failed the expected state check. The select and guard probes counted actual effects. | Source review must consider every ordering permitted by Go. |
| B26 | The analyzer identified three unused inputs. The mutation tests caught a shadow mistaken for a reference, a missing terminal edge and a broken scaffold. | A reference does not prove that a contract is honored. Advisory choices never gate the release. |
| B27 | Compiled cgo tests caught a missing buffer guard. Key tests caught a signed-zero mismatch. | Exercise each deployed ABI and encoding. |
| B28 | A second file view exposed missing publication through an alias. Unsupported operations were rejected. | The fixture covers Linux filesystem behavior. |
| B29 | A single condition check allowed two consumers to claim one item. A missing unlock stranded the release. Cancellation controls passed. | The tested schedules do not prove progress in all executions. |
| B30 | An invalid simulated routing table escaped detection only when its reserved-slot check was removed. | Target inventory, firmware and hardware validation remain with the adopter. |
| B31 | Digest substitution, excess consent, partial browser updates and unauthenticated media delivery each produced the expected failure. | The models supply no live scanner, browser, provider or media assurance. |

On each compiler, all 21 intact controls passed. The harness detected all
17 intended mutations. The analyzer also retained both memory diagnostics
on generated references. Inactive build tags, generated translations
and purposeful discards still require review.

## B32 · Assessment and deployment evidence

We expected a contributor-controlled record to be insufficient to establish
approval. The synthetic tests use ephemeral keys for independent reviewer
and runner roles, verify the subject and context and reject tampered
attachments. They exercise missing requirements and a reverse trace from
code to its owner and verification. The external control population remains
284. Even a complete set of self-reported decisions now yields `reported`.
An empty set is incomplete. This is separate from the GDCS verdict.

The deployment fixture runs with a fixed assessment date and an image
plus an operator-installed native component. The complete inventory passes.
Ten variations cover a wrong image, a missing runtime component, incorrect
version or digest, unapproved or unmaintained origin, missing owner or risk,
and overdue security or routine work. Each must yield only the expected
finding. The exercise cannot verify a production inventory or reviewer.

## B33 · Memory evidence and ownership

GDCS v3.0.0-rc.1 used the median for latency and throughput even for
workloads that intended a hard guarantee. A single failed trial could be
hidden among nine successful ones. The current evidence tests distinguish
per-trial hard bounds from explicitly statistical targets. They challenge
duplicate launches, malformed phases, incorrect signatures and unbalanced
adapter ledgers. A real Linux mapping exercises a live borrower during
close, cancellation and competing closers. Mutations lose a reservation or
assume an uncertain release succeeded. Both were detected on both pins.

The original diagnostic evidence remains in `evidence/memory/`.
The v5.0.0-rc.4 paired study used ten rounds per compiler.
All 960 phases passed, closing balances were zero and the output digests matched across both compilers. To repeat,
set `GDCS_MEMORY_CPUS=12,14` on the reference machine and use
`gdcsdev memory VERSION --release`
with each pinned version in a disposable checkout.

| Compiler | Phases | Worst observed phase p99 | Lowest throughput | Highest container peak |
|---|---:|---:|---:|---:|
| 1.26.12 | 480 | 0.785 ms | 22,155 ops/s | 62,844,928 bytes |
| 1.27.5 | 480 | 0.174 ms | 13,618 ops/s | 47,607,808 bytes |

These phases include forced checkpoints. The [continuous study](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/continuous/)
measures uninterrupted startup through drain on a shared machine. Its
measurements cannot establish production thresholds.

## B34–B35 · Mistake pairs and property tests

The [companion study](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/mutation-study/)
extends the six original hypotheses with separate tests of common mistakes,
nearby correct solutions and generated inputs. The 85 executable pairs
include only ten checker probes. Review prompts, the five classroom projects
and the 12 new fuzz targets have distinct denominators. Keep their results
separate from the B01–B33 counts and the original parser campaign.

## B36–B42 · Integrity and continuity

The [failure study](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/resilience-study/)
adds 24 top-level tests per compiler, including two on real PostgreSQL
sessions. The controls expose a double sale with no data race, retained
storage after a logical release, stale replies and a false availability
denominator. The source-bound records retain the test transcripts.
These experiments have their own hypotheses and scope.

RC4 extends the B42 fixture to 30 signed scenarios. It preserves a
confirmed shortfall even when clock order is unreliable. The separate
X02-M1 trial checks one payroll fault on 27 ordered triples and five
boundary cases. Both sets of assertions found all 21 wrong releases.
Only the additional source comparison identified the exact missing
and excess keys in its report. No new static analyzer is claimed.

## Release aggregation and candidate limits

In RC2 a local Go 1.26.12 self-check stopped during type checking when a
consumer test import was unavailable during editing. We reran the check on
the completed sources. Both Docker self-checks passed for both modules.
The two release batteries also passed again after retaining the B35 seed.

Outside the 11 groups, both compilers passed `TestReleaseMatrix` and
`TestClaimRestrictions`. The initial Docker self-check failed because
OpenSSH could not resolve the host UID. Both reruns passed with a
temporary container identity. The [release verifier](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/aggregation/)
rejected duplicate variants, expiry, a substituted artifact and an
unsigned decision. It preserved simultaneous failure and missing evidence.
The signed amd64 and arm64 statements were synthetic. No arm64 code ran.

## Conclusions

The controlled cases support all six hypotheses within the stated scope.
Retain behavioral tests alongside static analysis. Check ownership before
choosing a reuse strategy and preserve raw evidence through shutdown.
Require separate operational evidence for integrations. The study supports
the standard's engineering decisions without certifying any adopting system.

### Findings by hypothesis

| Hypothesis | Evidence from the study | Limit on interpretation |
|---|---|---|
| 1 · Adoption | The original 120 IDs remain available. Both compilers retained Go 1.26.12 formatting for ordinary files in the older module. | A Go 1.27-only file needs a capable formatter. The older compiler cannot validate its execution. |
| 2 · Detection | The analyzer controls and behavioral tests exposed different faults. The race detector exercised concurrent code. | A test can only observe paths that run. A successful scan cannot establish safety. |
| 3 · Memory | Retained views saved a copy but kept about 16 MiB alive in the burst. A native mapping changed Go heap figures more than process peaks. | Measure the whole process under the target load before choosing a representation. |
| 4 · Assessment | The assessment rejected a substituted reviewer signature and a modified attachment. A hard latency breach failed the gate. | The synthetic approvals cannot demonstrate actual review independence. |
| 5 · State | Tests distinguished incorrect ordering, handoff and publication through changes to observable state. | The fixtures model selected schedules and boundary conditions. |
| 6 · Collection | The uninterrupted workload captured automatic collection separately from the forced checkpoints. | A shared runner can validate the procedure. Set performance budgets on controlled hardware. |
