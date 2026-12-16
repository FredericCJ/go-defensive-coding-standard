<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# From a clean build to an assessment

## First run

Install the configuration, conformity and CI bundles together. Run
`GO_VERSION=1.27.5 sh ci/adopt.sh` from a disposable Linux amd64 checkout.
The default job evaluates sources, tests, dependencies and selected package
boundaries. Its summary says `assessment: checks`. Keep the ordinary job for
pull requests. Reserve a complete assessment for a reviewed revision.

Copy `docs/project.example.json` to `.gdcs.json`. Replace the sample values.
Record every discovered module directory relative to the Git root and the
exact language version from its go.mod. List all supported GOOS/GOARCH pairs.
Repeat the job for each compatible compiler, native target and tag combination.
An assessment covers one such combination. Reconcile the matrix under DEP-06.
Cross-build and layout jobs cannot close it.

Always include `baseline`. Add `service` for service endpoints, `open-source`
for public projects, `distribution` for shipped artifacts, `memory-sensitive`
for constrained workloads and `external-memory` for native allocations.
Use `--profile service` to add a preliminary scope on the command line.
The release assessment requires the profiles in the reviewed manifest.
For each exclusion, put the directive ID and specific reason in `exclusions`.
Confirm applicability independently, including paths excluded by build tags.

Use exact import paths in `adapters` and `tuning`. The typed analyzer resolves
function references even through import aliases. It flags syscall and x/sys/unix
Mmap and Munmap outside declared adapters and runtime.GC, FreeOSMemory,
SetGCPercent and SetMemoryLimit outside reviewed tuning packages. Inspect
external allocation, variable settings, wrappers and generated code separately.
Approval of a package never authorizes a violation of the pointer rules.

## Review packet

The JSON Schemas in `docs/project.schema.json` and `docs/evidence.schema.json`
describe the files. The checker also evaluates cross-file and temporal rules.
Keep the evidence outside the source tree. Use a trusted, immutable snapshot
of the approved tools, configuration and evidence. Mount inputs read-only,
with a separate empty output directory. Run untrusted tests in isolated
workers without credentials or confidential review materials. Supply only
sanitized review records and digests in the assessment environment.

Run `python3 tools/check-go.py --conformity --report-dir /out --evidence-dir /proof`
inside the reference image. On a clean committed checkout the checker writes
`context.json` before it reads the packet. The initial run with an empty proof
directory exits 2. Copy this context into `/proof/evidence.json` under
`context`. It binds the commit, manifest digest, edition, compiler, target,
cgo and build tags. Keep the same invocation and use fresh output on rerun.

Add a `records` object keyed by directive ID. The following is the shape of
one entry. Replace the example values and digest with actual evidence.

```json
{
  "CON-01": {
    "decision": "verified",
    "owner": "component owner",
    "reviewer": "independent reviewer",
    "date": "2026-12-16",
    "expires": "2027-03-16",
    "reason": "Ownership diagram reconciled with cancellation race tests",
    "file": "concurrency.txt",
    "sha256": "0000000000000000000000000000000000000000000000000000000000000000"
  }
}
```

Use `verified`, `failed`, `inapplicable` or `deviation`. Every applicable
non-advisory directive needs a decision. Attachments must resolve inside
the proof directory. Record an inapplicable decision with the exact manifest
reason. Core governance, required assessment controls and triggered workload
and external-memory obligations remain in force. A Required deviation adds
a `deviation` object with `id` (DEV-number), `scope`, `risk`, `alternatives`
and `compensation`. Attach the approved record. Keep the full decision
history, including false positives, in the deviation register. Distinct
names and valid hashes cannot establish reviewer authority, independence
or the truth of evidence. Verify those at a protected release gate.

## Workload budgets

Use an empty `workloads` object when no workload applies. For memory-sensitive
systems specify at least one named load, runner and limits in the manifest.
Freeze them before observing results. Include peak RSS and cgroup bytes,
p99 nanoseconds and minimum operations per second. Add limits for other
metrics where the application depends on them. Choose units and warmup
consistently across repetitions. Record GC metrics, phases and raw logs
under MEM-10, even when a metric has no threshold.

In the packet, each workload names the approved runner, `controlled: true`,
a relative JSON attachment, its SHA-256 and at least ten independent trials.
Each trial supplies every declared metric. The raw attachment repeats
`runner`, `trials`, `context`, the exact `load` string and `workload` name.
The checker reconciles both copies and evaluates the raw values. It takes
the maximum of each peak, the median of other metrics and applies a lower
bound only to `minOpsPerSecond`. The sample thresholds illustrate units.
Replace them with limits from the actual deployment. Verify runner identity
and isolation through protected CI records. Shared smoke jobs cannot supply
this evidence.

## Reading the result

Optional `controls` record external assessments keyed by versioned control ID.
Each supplies `status`, `evidence` and `rationale`. A separate security gap
report carries these decisions. A missing external control leaves a gap even
if the related GDCS decision passes.

Inspect `summary.json`, lint and boundary JSON/SARIF, `conformity.json`,
`decisions.csv` and `security-gaps.json`. A successful scope exits 0, a
blocking finding exits 1 and incomplete verification exits 2. Stop on either
nonzero outcome. An early failure can leave only a summary. Never reuse a
report directory. Treat the summary and its revision as authoritative.

## Migrating from version 2

The existing CLI continues to run without a manifest. Install the new
Dockerfile, lock, boundary analyzer source and scripts together. Refresh
the formatter calibration. Review DEP-01 and all new directives. Preserve
old decisions as history, reassess them against the new edition and explain
any newly applicable profiles. Use the migration matrix and the enforcement
CSV to assign reviewers before enabling the full release gate.
