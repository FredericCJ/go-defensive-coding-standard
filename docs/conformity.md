<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# From a clean build to an assessment

## Install outside the project

Use the configuration, conformity and CI archives from the same **v5**
edition. Verify each published release, archive and its provenance
against the expected publisher, build and revision. Check the downloaded
files against the verified `SHA256SUMS`. Extract the three archives together
into a fresh, dedicated directory outside the assessed checkout. Keep the
installation read-only for project jobs.

Export `GDCS_HOME` as that directory's absolute path. The kit contains
`bin/gdcs`, the typed analyzer `bin/gdcscheck`, the Docker build context and
the policy registers. Install the reviewed `.golangci.yml` at the project
root. Reconcile `.editorconfig` and `.gitattributes` with existing settings.
Copy the kit's `docs/project.example.json` to `.gdcs.json` and replace the
example data. Commit the project configuration through normal review.

Run the following commands at the Git root on Linux amd64 with Docker.
The example assumes all modules target Go 1.26.

```sh
"$GDCS_HOME/bin/gdcs" version
GO_VERSION=1.26.12 "$GDCS_HOME/bin/gdcs" adopt
GO_VERSION=1.27.5 "$GDCS_HOME/bin/gdcs" adopt
```

The `adopt` command builds the reference image, calibrates the project's
lint profile and runs checks in a separate container. It writes results
under `gdcs-reports/<compiler>/`. Preserve them before repeating that job.
Keep this output out of version control. The summary identifies the
assessment as `checks`. A release assessment also requires evidence specific
to the build and an independent source of trust.

## Choose a scope

Use manifest and packet format **5** with this edition. Versions 3 and 4
of the manifest can still run preliminary checks. Revisit earlier decisions,
recheck scope and collect fresh evidence when the checker changes. Retain
the old reports as history.

Record every discovered module directory relative to the Git root and the
exact language version from its go.mod. List all supported GOOS/GOARCH pairs.
Repeat the job for each compatible compiler, native target and tag combination.
An assessment covers one such combination. Use `gdcs aggregate` to reconcile
signed job evidence against the independently approved release plan.
Cross-build and layout jobs cannot close it. A module targeting Go 1.27
requires Go 1.27.5. Both compilers use Go 1.26.12 formatting for a Go
1.26 module unless the file's build constraint requires Go 1.27. In that
case, use the 1.27.5 formatter. Review nested modules, `testdata`, `vendor`
and generated sources against the actual product. Preliminary jobs can use
`--module` after inventory and formatting. A full run checks the entire
discovered module set.

Always include `baseline`. Add `service` for service endpoints, `open-source`
for public projects, `distribution` for shipped artifacts, `memory-sensitive`
for constrained workloads and `external-memory` for native allocations.
Explain each inclusion and omission in `profileReasons`. Use `--profile service`
for a preliminary scope. The complete assessment uses the reviewed manifest.
List all product requirement IDs for the assessed target in `requirements`.
For each exclusion, put the directive ID and specific reason in `exclusions`.
Confirm the deployment roles and omitted paths against independent records.

Use exact import paths in `adapters` and `tuning`. The analyzer resolves
function references even through import aliases. It flags syscall and x/sys/unix
Mmap and Munmap outside declared adapters and runtime.GC, FreeOSMemory,
SetGCPercent and SetMemoryLimit outside reviewed tuning packages. Inspect
external allocation, settings, wrappers and generated code separately.
Approval of a package never authorizes a violation of the pointer rules.
The analyzer also checks unused named inputs and implicit octal literals
in the active handwritten source. Inspect other build configurations separately.

## Establish independent trust

Use a protected job with a complete, reviewed, committed checkout and a trusted
installation of the checker. Remove untracked files from the assessment scope
by starting with a fresh clone. The full check rejects hidden index entries
such as `skip-worktree` and `assume-unchanged`, and ignored Go inputs.
Before executing project code, compare tool and policy inputs with the
approved release. Isolate tests from release authority.
Mount only sanitized evidence and **public** trust data into the job.
Keep signing keys, privileged services and writable shared state inaccessible.
Verify the final report in a protected promotion step. A project able to
replace its own checker, key list or final report can fabricate results.

The operator supplies a separate read-only policy file. Its `owners` array
contains canonical account IDs. Its `reviewers` and `runners` objects map
authorized principal IDs to distinct OpenSSH Ed25519 public keys. Each value
contains the algorithm and key body with a single separating space and no
comment. The following placeholders illustrate the structure.

```json
{
  "owners": ["ingest-team"],
  "reviewers": {"reviewer-7": "ssh-ed25519 REPLACE_WITH_REVIEWER_PUBLIC_KEY_BODY"},
  "runners": {"dedicated-amd64": "ssh-ed25519 REPLACE_WITH_RUNNER_PUBLIC_KEY_BODY"}
}
```

Use an empty runner map where no workload applies. Audit account aliases,
key ownership, job isolation and reviewer independence outside the packet.
Remove expired or revoked keys in the protected policy. A policy change
changes the subject context, requiring new approvals. Verification requires
OpenSSH and an account recognized by the container. Use the default image UID.

## Bind the subject

The operator chooses a nonempty candidate artifact such as an executable
or a library source archive and independently verifies it against the
expected build. The following example assumes absolute host paths in
`POLICY`, `SUBJECT`, `PROOF`, `OUT` and a local vulnerability database in
`DB`. Keep these outside the checkout. Mount the policy, subject and proof
from distinct locations. Use a clean copy containing only reviewed inputs.
Give the default container account (UID 10001) read access to the inputs
and write access to a fresh, empty output directory. Never reuse an input
directory as output. Prepare any required module cache in advance and
mount it read-only with `GOMODCACHE` set to its container path. The example
assumes no dependency downloads are needed.

```sh
image=$(docker build -q --platform linux/amd64 \
  --build-arg GO_VERSION=1.27.5 "$GDCS_HOME")
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
  --mount "type=bind,src=$PWD,dst=/src,readonly" \
  "$image" gdcs test-profile
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
  --cpus 4 --memory 5g --pids-limit 1024 \
  --mount "type=bind,src=$PWD,dst=/src,readonly" \
  --mount "type=bind,src=$POLICY,dst=/policy.json,readonly" \
  --mount "type=bind,src=$SUBJECT,dst=/subject,readonly" \
  --mount "type=bind,src=$PROOF,dst=/proof,readonly" \
  --mount "type=bind,src=$OUT,dst=/out" \
  --mount "type=bind,src=$DB,dst=/db,readonly" \
  -e GOPROXY=off -e GOVULNDB=file:///db "$image" \
  gdcs check --conformity --trust-policy /policy.json \
  --subject /subject --evidence-dir /proof --report-dir /out
```

Require the image build and calibration to succeed first. On an initial
`gdcs check` run with an empty proof directory expect exit 2 and
`context.json`. Bind exactly that object into the packet and each raw
workload file. It includes the source revision, manifest, module map,
subject, policy, edition, compiler, target, cgo, tags and input hashes.
A fresh run must reproduce it. The checker compares its context and packet
before and after module checks. Separately record the image identity,
vulnerability database origin, digest and scan time, and the source and
identity of any external module replacements. Assess the complete build
matrix and verify how each artifact was produced from its stated sources.

## Prepare the evidence packet

The JSON Schemas in `docs/project.schema.json` and `docs/evidence.schema.json`
describe the two files. Under the latter schema, `$defs.policy` describes
the independent policy and `$defs.measurement` describes a raw workload file.
The checker also enforces cross-file, temporal and arithmetic constraints.

The top-level fields of `evidence.json` are `version` (5), `context`,
`records`, `trace`, `ledger`, `workloads` and optional `controls`.
Use empty objects for inapplicable ledgers and workloads. Supply one record
per active non-advisory ID, including directly checked rules. Here is a
single entry of `records`.

```json
{
  "GOV-09": {
    "decision": "verified",
    "owner": "ingest-team",
    "reviewer": "reviewer-7",
    "date": "2026-12-16",
    "expires": "2027-03-16",
    "reason": "Trace reconciled against supported decoder variants",
    "file": "trace-review.txt",
    "sha256": "0000000000000000000000000000000000000000000000000000000000000000"
  }
}
```

Use `verified`, `failed`, `inapplicable` or `deviation`. Replace the example
dates and digest. Expiry takes effect at the start of the named UTC day.
Attachments must be nonempty and resolve inside the proof directory.
An inapplicable decision needs the exact manifest reason. Core governance,
assessment controls and triggered memory obligations remain in force.
A Required deviation requires a `deviation` object with `id` (DEV-number),
`scope`, `risk`, `alternatives` and `compensation`. Attach the approved record.
Omit that object on all other decisions.
Retain full decision history including false positives in the deviation register.

For GOV-09, map every declared product requirement to one or more trace entries
and cover every module. Each entry identifies an owner, module, implementation,
verification method and evidence record with a matching owner. For example,
the `trace` object could contain the following mapping.

```json
{
  "REQ-17": [{
    "owner": "ingest-team",
    "module": ".",
    "symbol": "decoder.Read",
    "verification": "TestLimit checks rejection before allocation",
    "evidence": "GOV-09"
  }]
}
```

Inspect the generated reverse index against shipped code, critical branches,
generated inputs and dependency contracts. The checker validates trace
structure and matching ownership. Use a string directive ID for `evidence`.
The checker rejects duplicate links within a requirement. A reviewer must confirm that each named
symbol exists and the linked verification exercises the stated invariant.

## Sign and verify

First, the trusted measurement service signs each raw workload JSON file
before handing it to the assessor. For example, this command creates
`measurements.json.sig` alongside `measurements.json`.

```sh
ssh-keygen -Y sign -f "$RUNNER_KEY" -n gdcs-workload measurements.json
```

Then each named reviewer inspects the completed packet and its attachments
and signs the exact bytes of `evidence.json`. In a separate private signing
environment, reviewer `reviewer-7` could use the following command.

```sh
ssh-keygen -Y sign -f "$REVIEWER_KEY" -n gdcs-review <evidence.json >approval-reviewer-7.sig
```

Place all `approval-ACCOUNT.sig` files beside `evidence.json`. Run the same
assessment using a fresh report directory. Bind the packet digest and subject
to the promotion record. A signature establishes the key and signed bytes.
The operator must still verify the approved roles, revocation, evidence
substance, measurement completeness and actual runner isolation.

## Workload gates

For each `memory-sensitive` workload, predeclare the runner, load, limits,
`median` list, trial count (10 to 4,096) and minimum successful latency
samples per service phase (at least 100). The reviewed manifest binds the
plan through its digest in each signed context. Replace the example's dummy
input digest and test environment with actual values.

- `launches` lists distinct planned IDs, one per trial. Freeze them before
  starting the supervisor.
- `schedule.input` is the SHA-256 digest of the exact input. The runner
  must echo it in every trial. The observed `environment` must match
  `schedule.environment`, including hardware, runtime settings, isolation,
  sampling, the arrival model (`open` or `closed`) and positive concurrency.
- `schedule.phases` specifies startup, steady traffic, burst, recovery and
  drain. Each phase sets a positive `target` and an absolute `tolerance`
  smaller than the target. Choose `durationNs` for elapsed nanoseconds or
  `operations` for a count of successful operations. Both bounds are inclusive.
  With a 60-second target and 100 ms tolerance, the steady phase must last
  from 59.9 to 60.1 seconds. A matching load description alone cannot pass.

Review warmup, timing, cancellation and invalidation criteria. Run continuously
without injected collections. Keep forced-GC experiments separate.

Each workload name under packet `workloads` maps to `runner`, relative
`file` and its `sha256`. The signed file contains `runner`, `workload`,
the manifest's exact `load`, `context`, `environment` and `trials`.
Each trial identifies an `id`, `job`, `started` timestamp with timezone,
`input` digest and `outcome`. Reconcile all IDs exactly once and use unique
job/start pairs. Equal observations are valid. A `completed` trial requires
an adapter ledger and all five phases. An `aborted`, `invalidated` or
`failed` trial requires a `reason` and omits phases and ledger. All three
leave coverage incomplete. A `failed` disposition also records MEM-09.
An unregistered replacement cannot fill a missing launch. Retain the
supervisor log, any partial observations and the original decision. Bind
retries to a newly reviewed plan. The checker cannot observe undeclared
attempts or attest to the truth of reported runtime settings.

| Observation | Interpretation |
|---|---|
| Operations and latency | Record successful operations, errors and timeouts separately. Latency histogram pairs give an increasing upper bound in ns and a positive count for that bucket alone. Counts sum to successful operations. |
| Throughput and p99 | For steady, burst and recovery, compute operations per elapsed second and the upper bound containing the nearest-rank p99. Use the lowest rate and highest p99 of those phases for the trial. |
| Allocation | Report byte and object deltas per phase. Gate the greatest bytes/op and allocs/op across service phases when specified. |
| Memory | Retain runtime-managed, live, scannable, resident and cgroup observations plus process, cgroup and external peaks through drain. Avoid adding overlapping counters. |
| GC | Sum per-phase cycle and CPU-second deltas over the uninterrupted launch. Distinguish valid zero deltas from unavailable telemetry. |

An empty `median` list makes every declared bound hard. A single excessive
peak, slow trial, failed operation or timeout fails the gate. Only named
non-peak metrics use a median of trial summaries. This statistic is distinct
from a pooled request percentile. Choose a sample size appropriate to the
claim. Missing metrics, unverifiable signatures and interrupted records are
incomplete. Record demonstrated budget failures even if the process dies
before it can write a full report. Preserve the failure at the protected gate.

## External memory

For every adapter, declare an `envelopes` entry keyed by its exact import path
with positive `quotaBytes`, `peakRSSBytes` and `peakCgroupBytes`. This applies
even when no general workload profile is selected. Provide a matching packet
`ledger`. Each row records the initial balance, total additional reservations,
total releases, peak outstanding bytes, final balance, RSS and cgroup peaks,
open borrow count and unresolved releases. See `$defs.ledger` for exact fields.
A release needs a reconciled balance, zero open borrows, no uncertain releases
and compliance with all ceilings. Include refusal, cancellation and rollback
under contention in the reviewed evidence.

When both profiles apply, also record a ledger per workload trial and declare
`peakExternalBytes` in its limits. Every adapter row must match that trial's
process and cgroup peaks. The combined external peak must lie between the
largest individual peak and the sum of individual peaks. Individual peaks
may occur at different times. Capture them over the same scope.

## Interpret the result

Inspect `summary.json`, lint and boundary JSON/SARIF, `context.json`,
`conformity.json`, `decisions.csv` and `security-gaps.json` as applicable.
Individual review decisions and measured findings are separate.
`conformity.json` records `findings`, `missing`, `gaps` and `complete`.
A signed timeout in a short phase produces both a finding and a gap. A
measurement without a valid runner signature establishes a gap only.
A successful scope exits 0. A confirmed blocking finding exits 1 even when
coverage gaps remain. Incomplete verification alone exits 2.
Stop on either nonzero outcome. An early failure can leave only a
summary. Invalid setup or output paths can prevent any report from being
written. Never reuse a report directory or promote a partial run. Require
exit 0, a fresh `summary.json` with `assessment` set to `conformity` and
`status` set to `passed`, a matching passed `conformity.json` with
`complete` true and empty findings, missing and gap lists, and the expected
context and packet digest. Verify these in a protected job before promoting
a subject. A single passing configuration covers only its reviewed scope.

The optional `controls` object records decisions by versioned external ID
with `status`, `evidence` and `rationale`. The security report binds its
register digest and context to the assessment. A complete set of external
statements with a verification in each framework can have status `reported`.
The gap file can be written before all signatures have been verified.
Assess the external evidence independently. Missing controls leave external
gaps even when the GDCS decision succeeds.
