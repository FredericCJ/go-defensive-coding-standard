<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Validation and experiment notes

**GDCS 4.0.0-rc.1 · 16 December 2026 · Linux amd64**

## Findings and hypotheses

The strongest result for a Go adopter is the distinction between allocating
less and retaining less. Keeping small views saved a copy but retained about
16 MiB more live storage during a synthetic burst. Changing the node layout
reduced scannable heap while slowing traversal. Moving a payload into an
8 MiB mapping reduced Go heap figures with little change in container peaks.
These results support workload budgets and selective optimization. Each
technique remains advisory.

We tested six hypotheses.

1. Preserving v2 identifiers and formatter selection would let existing modules adopt the new checks.
2. Source checks and behavioral tests would catch different classes of faults.
3. Allocation, retention, scanning and process memory could move independently.
4. A release assessment would reject incomplete or inconsistent evidence even when compilation succeeded.
5. State assertions would detect incorrect ordering, handoff and publication even where ordinary Go types allow the operation.
6. Uninterrupted trials would make it possible to observe natural GC separately from the forced retention checkpoints.

The study uses synthetic projects, this repository and controlled negative cases.
No external production project, identity provider, hosted GitLab pipeline or
customer workload supplied evidence. The independent review gap under
GOV-04 remains open. The historical v2 study is archived separately in
`docs/validation-v2.md` and `evidence/v2.0.1/`.

## Methodology and reproduction

Use a clean copy of the signed candidate, Linux amd64, Docker with cgroup v2 and the image
digests in the Dockerfile. The main battery runs with four CPU equivalents,
5 GiB of memory, a 1,024-process ceiling, no network and a read-only source
mount. The memory trials use two CPUs, 256 MiB and 128 processes.
The checker comparison uses four CPUs, 4 GiB and 512 processes. The experiment uses a
separate read-only Go vulnerability database last modified 2026-12-11.
Its archive SHA-256 is
`67c6de7baab4bbcd65ab825ad0d10bb57ad2e7cca45fa7219fb84b42f568aae2`.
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
GDCS_CPUSET=0,2,4,6 gdcsdev battery 1.26.12 --release
GDCS_CPUSET=16-19 gdcsdev battery 1.27.5 --release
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

### Worked examples in v4.0.0-rc.1

We expected the same examples to appear in both publications, with the
same line numbers, emphasis and source text. We compared the printed and
web entries against the register and the 165 pairs of source excerpts.
The PDF expands tabs at eight-column stops. The website preserves the
source characters when copying. The chapter examples above remain a
separate compilation check.

The illustrations group runs inside each reference image.
The Go build runs in a temporary module. Only selected deterministic cases
execute. The other records illustrate configuration and review decisions.

| Check | Expected and observed on each compiler |
|---|---|
| 119 Go pairs | 236 excerpts compiled. The two brace placement errors produced their expected diagnostics. |
| 52 behavior tests | Each contrast distinguished the defect from the correction on the same input. |
| 46 other pairs | The publication checks inspected all 92 excerpts. Structured formats received syntax checks. |

The negative examples isolate one property. Compilation alone cannot
establish conformity. An illustrative review record cannot confer an
approval. The candidate keeps the obligations and examples of v3.1.0.
The comparison covers the new checker and refreshed memory measurements.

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
| 1.26.12 | 11,533,864 | 1.26 |
| 1.27.5 | 6,057,705 | 1.26 and 1.27 |

The release runs shared a host. We assigned logical CPUs 0, 2, 4 and 6
to Go 1.26.12 and CPUs 16–19 to Go 1.27.5. Different core types and
concurrent activity preclude speed comparisons from these counts.

The older compiler rejected the 1.27 module as intended. Both compilers
used 1.26.12 formatting on the older module. The four-module workspaces
passed ordinary and race-enabled tests. The study cross-built linux/386,
linux/arm64 and js/wasm. Those binaries were not executed. The eight
B08 controls covered dependency state, build tags and scanner outcomes.
B11 verified failure reporting for broken configuration, missing tools,
incorrect pins, stale suppression and formatting drift. No successful
scan of this small corpus can establish the absence of vulnerabilities.

## B12 · Distribution

We expected three archives to install together outside this repository.
The consumer test extracts the configuration, conformity and CI archives
from one distribution into a fresh external kit. It creates a separate
Git checkout for the count module, installs a sample manifest, validates
the two templates and runs the GitLab matrix commands locally through
Docker. Each job must report exactly one passing module and 284 missing
external assessments. A hosted GitLab runner was outside this study.

The build includes seven archives, two PDFs, two Linux amd64 binaries,
a SHA-256 manifest and an SPDX 3.0.1 inventory. The inventory reconciles
the pinned module graph and the dependencies linked into each executable.
The release job reserves signing and immutable publication for a tagged
build. A PR preview has no release attestation.

### Checker migration

We expected equal findings and lower startup costs. Each compiler ran
one initial and six warm pairs for layout and native checks on the same
small count module. All 56 invocations passed. Normalized report digests
matched within each compiler and mode. Separate defect fixtures covered
findings and incomplete inputs during the side-by-side migration.

| Compiler | Layout wall time, median | Native wall time, median | Image size change |
|---|---|---|---|
| 1.26.12 | 54.93 → 21.37 ms | 2.170 → 2.151 s | +0.81% |
| 1.27.5 | 54.45 → 20.96 ms | 2.160 → 2.136 s | +0.80% |

Each arrow compares v3.1.0 with the Go kit. Layout improved in every
warm pair. Native ranges overlapped. The evidence supports a startup
benefit for this case and gives no basis for projecting a general speedup.
See `docs/migration-study.md` for the protocol, CPU, peak RSS and allocation
observations. No equivalent Python allocation series was available.

The project checks its own two implementation modules. A separate gate
enumerates eight fixture modules, including the continuous driver also
checked above. It demands the precise diagnostics of
intentional counterexamples. We corrected 24 of 29 original lint findings
in the boundary fixtures. The five expected findings include two cgo-generated imports and a nilness warning. See the fixture review for the individual dispositions.
The scope selects 148 directives, including 137 non-advisory ones.
Automated verification leaves independent GOV-04 review outstanding.

## B13 · Engineering comparison

We expected a disposition for every provision and a migration decision for
every v2 ID. The inventory contains 143 BARR-C lettered provisions,
99 CERT C rules and 223 MISRA C:2025 identifiers. The comparison records
53 direct relationships, 238 adaptations, 66 boundary cases and 108
inapplicable entries, including the inactive identifier. Each of the 18
published gaps and six further audit findings now has a Go disposition.
Eight malformed inventory controls were rejected. Relative to v2.0.1,
113 obligations carry over, seven change and 45 are new. Relative to the
v3.0.0-rc.1, 137 carry over, ten change and 18 are new.

The authorized AI-assisted check matched body and summary identifiers in
the licensed edition, checked indexed topics and reviewed applicability
against actual GDCS requirements. The reviewed-content digest covers the
MISRA rows and their linked GDCS entries, excluding revision labels.
Changing a covered obligation requires a new review. Public validation
cannot reproduce a private document comparison. A disposition communicates
the engineering decision, including scope differences and exclusions.
It grants no certification or automatic waiver.

## B14–B22 · Security and memory

Use the [security study](https://fredericcj.github.io/go-defensive-coding-standard/v4.0.0-rc.1/security/) and [memory measurements](https://fredericcj.github.io/go-defensive-coding-standard/v4.0.0-rc.1/memory/)
for the procedures, paired observations and directive-level conclusions.
Each compiler passed 36 race-enabled security cases and five register tests.
Ten interleaved pairs per workload yielded 960 phase observations and
40 microbenchmark invocations across both compilers, each measuring two variants. Shared hardware
and synthetic work limit generalization.

## B23–B24 · Assessment and adoption

We expected incomplete evidence to prevent a successful release decision.
The checks on each toolchain exercised manifest errors, invalid approvals,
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

A separate [CLI exercise](https://fredericcj.github.io/go-defensive-coding-standard/v4.0.0-rc.1/migration-study/)
used both modules at signed revision `2ecd317` and the project manifest.
Both compilers returned exit 2 for missing evidence, 0 for the synthetic
packet and 2 after one newline was appended without a new signature.
The 31 applicable external assessments stayed missing.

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
The new paired study used ten rounds per compiler.
All 960 phases passed, closing balances were zero and the output digests matched across both compilers. To repeat,
set `GDCS_MEMORY_CPUS=12,14` on the reference machine and use
`gdcsdev memory VERSION --release`
with each pinned version in a disposable checkout.

| Compiler | Phases | Worst observed phase p99 | Lowest throughput | Highest container peak |
|---|---:|---:|---:|---:|
| 1.26.12 | 480 | 2.862 ms | 11,644 ops/s | 59,875,328 bytes |
| 1.27.5 | 480 | 3.851 ms | 5,169 ops/s | 52,371,456 bytes |

These phases still include forced checkpoints. The separate uninterrupted
experiment records startup through drain. It tests the measurement protocol
on a shared machine. Its performance figures are unsuitable as production
thresholds. See the [continuous study](https://fredericcj.github.io/go-defensive-coding-standard/v4.0.0-rc.1/continuous/) for numbers and
the sampling limits.

## Release history of v3.0.0

Before promotion we downloaded [v3.0.0-rc.2](https://github.com/FredericCJ/go-defensive-coding-standard/releases/tag/v3.0.0-rc.2)
from GitHub. We verified the release attestation, the 11 attached files
and the build attestations against the signed tag, expected source
commit and release workflow. The checksum catalogue matched the local
build. The downloaded source reproduced the offline evidence checks.
Both GitLab matrix jobs ran successfully from fresh extractions of the
downloaded configuration, conformity and CI bundles. The deployed
candidate and the three earlier handbook archives remained accessible.

The v3.0.0 edition preserved the 165 directives, checkers, profile
definitions and control relationships of v3.0.0-rc.2. The release labels and
generated edition metadata changed. The directive revision fields
retain the last change to each obligation. The calibration run was repeated
on the stable inputs, including the 60-second fuzz targets. Compare the
candidate and stable execution counts as workload-dependent observations.
The diagnostic and continuous datasets are shared across the two editions.
Their pinned workloads, binary inputs and acceptance rules are unchanged.

## Conclusions

The controlled cases support all six hypotheses within the stated scope.
Retain behavioral tests alongside static analysis. Check ownership before
choosing a reuse strategy and preserve raw evidence through shutdown.
Require separate operational evidence for integrations. The study supports
the standard's engineering decisions without certifying any adopting system.

### Findings by hypothesis

| Hypothesis | Evidence from the study | Limit on interpretation |
|---|---|---|
| 1 · Adoption | The original 120 IDs remain available. Both compilers selected Go 1.26.12 formatting for the older module. | The older runner cannot validate a module targeting Go 1.27. |
| 2 · Detection | The analyzer controls and behavioral tests exposed different faults. The race detector exercised concurrent code. | A test can only observe paths that run. A successful scan cannot establish safety. |
| 3 · Memory | Retained views saved a copy but kept about 16 MiB alive in the burst. A native mapping changed Go heap figures more than process peaks. | Measure the whole process under the target load before choosing a representation. |
| 4 · Assessment | The assessment rejected a substituted reviewer signature and a modified attachment. A hard latency breach failed the gate. | The synthetic approvals cannot demonstrate actual review independence. |
| 5 · State | Tests distinguished incorrect ordering, handoff and publication through changes to observable state. | The fixtures model selected schedules and boundary conditions. |
| 6 · Collection | The uninterrupted workload captured automatic collection separately from the forced checkpoints. | A shared runner can validate the procedure. Set performance budgets on controlled hardware. |
