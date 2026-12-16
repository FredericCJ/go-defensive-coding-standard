<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# From a clean build to an assessment

## Choose a scope

Install the configuration, conformity and CI bundles from one edition.
Run `GO_VERSION=1.27.5 sh ci/adopt.sh` in a disposable Linux amd64 checkout.
The default pull request job checks sources, tests, dependency risks and
selected Go constructs. Its summary says `assessment: checks`. A release
assessment also requires evidence specific to the build and a separate
source of trust.

Copy `docs/project.example.json` to `.gdcs.json`. Replace the example data.
Use manifest and packet format **4** with this edition. A version 3 manifest
can still run preliminary checks. Migrate earlier decisions by reviewing
the changed obligations, rechecking scope and collecting new evidence.
Retain the old reports as history.

Record every discovered module directory relative to the Git root and the
exact language version from its go.mod. List all supported GOOS/GOARCH pairs.
Repeat the job for each compatible compiler, native target and tag combination.
An assessment covers one such combination. Reconcile the matrix under DEP-06.
Cross-build and layout jobs cannot close it.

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

## Establish independent trust

Use a protected job with a clean, reviewed, committed checkout and a trusted
installation of the checker. Before executing project code, compare tool and
policy inputs with the approved release. Isolate tests from release authority.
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

The operator chooses a nonempty released artifact such as an executable
or a library source archive and independently verifies it against the
expected build. The following example assumes absolute host paths in
`POLICY`, `SUBJECT`, `PROOF`, `OUT` and a local vulnerability database in
`DB`. Keep these outside the checkout. Mount the policy, subject and proof
from distinct locations. Give the default container user write access
to the empty output directory. Prestage any private module dependencies.

```sh
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
  -v "$PWD:/src:ro" -v "$POLICY:/policy.json:ro" -v "$SUBJECT:/subject:ro" \
  -v "$PROOF:/proof:ro" -v "$OUT:/out" -v "$DB:/db:ro" \
  -e GOVULNDB=file:///db gdcs:1.27.5 \
  python3 tools/check-go.py --conformity --trust-policy /policy.json \
  --subject /subject --evidence-dir /proof --report-dir /out
```

On a first run with an empty proof directory expect exit 2 and
`context.json`. Bind exactly that object into the packet and each raw
workload file. It includes the source revision, manifest, module map,
subject, policy, edition, compiler, target, cgo, tags and input hashes.
A fresh run must reproduce it. Assess the complete build matrix and verify
the relationship of each subject to its sources and build process separately.

## Prepare the evidence packet

The JSON Schemas in `docs/project.schema.json` and `docs/evidence.schema.json`
describe the two files. Under the latter schema, `$defs.policy` describes
the independent policy and `$defs.measurement` describes a raw workload file.
The checker also enforces cross-file, temporal and arithmetic constraints.

The top-level fields of `evidence.json` are `version` (4), `context`,
`records`, `trace`, `ledger`, `workloads` and optional `controls`.
Use empty objects for inapplicable ledgers and workloads. Supply one record
per active non-advisory ID. Here is a single entry of `records`.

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
A Required deviation adds a `deviation` object with `id` (DEV-number),
`scope`, `risk`, `alternatives` and `compensation`. Attach the approved record.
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
generated inputs and dependency contracts. A resolved symbol label alone
cannot establish that the implementation or test satisfies an invariant.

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

For each `memory-sensitive` workload, predeclare the named runner, load,
trial count (at least ten), minimum latency samples per service phase
(at least 100), limits and a `median` list. Specify hardware, concurrency,
warmup, timing, cancellation, and invalidation criteria in the protocol.
Preserve all failed and excluded launches with reasons. Require cold startup,
steady work, burst, recovery and final drain without injected collections.
Keep forced-GC retention experiments separate.

Each workload name under packet `workloads` maps to `runner`, relative
`file` and its `sha256`. The signed file contains `runner`, `workload`,
the manifest's exact `load`, `context`, `environment` and `trials`.
Record hardware, runtime settings, isolation and sampling in the environment.
Each trial identifies a unique launch ID, job, timestamp with timezone,
input digest, adapter ledger and five phase objects. Repeated run IDs and
duplicate job/start pairs are rejected. Equal observations are valid.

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
Individual review decisions and measured findings are separate. A successful
scope exits 0, a confirmed blocking finding exits 1 and incomplete verification
exits 2. Stop on either nonzero outcome. An early failure can leave only a
summary. Never reuse a report directory or promote a partial run.

The optional `controls` object records decisions by versioned external ID
with `status`, `evidence` and `rationale`. The security report binds its
register digest and context to the assessment. A complete set of external
statements has status `reported`. Assess it independently. Missing controls
leave external gaps even when the GDCS decision succeeds.
