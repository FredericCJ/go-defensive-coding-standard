<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Validation and experiment notes

**GDCS 3.0.0-rc.1 · 16 December 2026 · Linux amd64**

## Findings and hypotheses

The strongest result for a Go adopter is the distinction between allocating
less and retaining less. Keeping small views saved a copy but retained about
16 MiB more live storage during a synthetic burst. Changing the node layout
reduced scannable heap while slowing traversal. Moving a payload into an
8 MiB mapping reduced Go heap figures with little change in container peaks.
These results support workload budgets and selective optimization. Each
technique remains advisory.

We tested four hypotheses.

1. Preserving v2 identifiers and formatter selection would let existing modules adopt the new checks.
2. Source checks and behavioral tests would catch different classes of faults.
3. Allocation, retention, scanning and process memory could move independently.
4. A release assessment would reject incomplete or inconsistent evidence even when compilation succeeded.

The preview uses synthetic projects and deterministic negative controls.
No production repository, identity provider, hosted GitLab pipeline or
customer workload supplied evidence. The independent review gap under
GOV-04 remains open. The historical v2 study is archived separately in
`docs/validation-v2.md` and `evidence/v2.0.1/`.

## Methodology and reproduction

Use the tagged source, Linux amd64, Docker with cgroup v2 and the image
digests in the Dockerfile. The ordinary jobs run with four CPU equivalents,
5 GiB of memory, a 1,024-process ceiling, no network and a read-only source
mount. Tool installation occurs during image build. The experiment uses a
separate read-only Go vulnerability database last modified 2026-12-11.
Its archive SHA-256 is
`67c6de7baab4bbcd65ab825ad0d10bb57ad2e7cca45fa7219fb84b42f568aae2`.
A future database can change the result. Historical records preserve its
digest and the tested files. The database is supplied separately.

Run the following commands on a disposable full checkout. The recorder
writes replacement measurements, so retain the published logs for comparison.
Use only a trusted database archive. Verify the new results and update the
reported counts before publishing another edition.

```sh
python3 tools/generate.py --check
python3 standard/tests.py
python3 tools/lineage.py --check
python3 ci/record.py 1.26.12 /data/vulndb.zip
python3 ci/record.py 1.27.5 /data/vulndb.zip
python3 ci/memory.py --verify --tables
sh publishing/build.sh
python3 ci/consumer.py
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
| 1.26.12 | 9,995,807 | 1.26 |
| 1.27.5 | 9,212,595 | 1.26 and 1.27 |

The older compiler rejected the 1.27 module as intended. Both compilers
used 1.26.12 formatting on the older module. The four-module workspaces
passed ordinary and race-enabled tests. The study cross-built linux/386,
linux/arm64 and js/wasm. Those binaries were not executed. The eight
B08 controls covered dependency state, build tags and scanner outcomes.
B11 verified failure reporting for broken configuration, missing tools,
incorrect pins, stale suppression and formatting drift. No successful
scan of this small corpus can establish the absence of vulnerabilities.

## B12 · Distribution

We checked that the bundles reconstruct an adopter from the sample count
module. We extracted configuration, conformity and CI archives into a clean
directory, installed an example manifest, parsed the GitLab matrix and ran
its shell jobs in Docker. The initial version assumed a private directory
was always present. Docker could not create the missing mount point on a
read-only checkout. Conditional masking fixed both configurations. Both
jobs passed. All 284 external assessments were still missing, as expected.

The publication checks validate REUSE information, generated reference
pages, historical archives, PDF text and bookmarks, checksums and SPDX
3.0.1 structure. GitHub signs build provenance in the release workflow.
Verify the immutable release and its assets independently after publication.

## B13 · Engineering comparison

We expected a disposition for every provision and a migration decision for
every v2 ID. The inventory contains 143 BARR-C lettered provisions,
99 CERT C rules and 223 identifiers from public MISRA C:2025 indexes.
The comparison records 65 direct relationships, 213 adaptations, 62 boundary
cases, 107 inapplicable provisions and 18 unresolved gaps. Eight malformed
inventory controls were rejected. Of the original 120 obligations, DEP-01
now includes the new analyzer and 119 were carried over. The release adds
27 directives. Authorized primary MISRA verification remains outstanding.
See the crosswalk for the engineering reasoning and all gaps.

## B14–B22 · Security and memory

Use the [security study](https://fredericcj.github.io/go-defensive-coding-standard/v3.0.0-rc.1/security/) and [memory measurements](https://fredericcj.github.io/go-defensive-coding-standard/v3.0.0-rc.1/memory/)
for the procedures, paired observations and directive-level conclusions.
Each compiler passed 36 race-enabled security cases and five register tests.
Ten interleaved pairs per workload yielded 960 phase observations and
40 separate microbenchmark runs across both compilers. Shared hardware
and synthetic work limit generalization.

## B23–B24 · Assessment and adoption

We expected incomplete evidence to prevent a successful release decision.
Eleven tests per toolchain exercised manifest errors, invalid approvals,
missing decisions, changed revisions or attachments, mismatched raw trials,
budget breaches, a valid Required deviation, independent security gaps,
Go package boundaries and adoption. The analyzer identified aliased GC
and memory-mapping references, accepted declared packages and ignored a
same-named local function. The boundary tests verify package references.
The safety of the implementation still requires review.

In a separate signed disposable checkout on Go 1.27.5, the native assessment
returned 2 for a missing packet, 0 for a complete synthetic fixture and 2
after changing an attachment or introducing an ignored Go file. This tests
the mechanics of the gate. The example approvals provide no real assurance.

## Conclusions

All four hypotheses held within these fixtures. Preserve behavioral tests
alongside static analysis, assign explicit owners to retained state and use
process-wide measurements for decisions about external memory. Current
results support a release candidate. Stable publication requires closing
the comparison gaps and completing the private primary-source review.
