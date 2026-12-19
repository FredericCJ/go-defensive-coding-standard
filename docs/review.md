<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go change review

**GDCS:2027 pilot · 5.0.0-rc.4**

Use this checklist to prepare evidence. Keep the final release decision
and its independent authorization separate from the change review.

Record the full commit ID, repository, GDCS edition, author, reviewer,
modules, platform, build tags, cgo setting, tool versions and retained CI
evidence. A change in build inputs or revision can invalidate earlier evidence.

For each applicable directive, record the ID, outcome, evidence and any linked
decision. Assess separable duties individually. In a signed packet use
`verified`, `deviation`, `failed` or `inapplicable` as warranted. Report a
missing decision as a gap. Explain each exclusion. A false positive needs
evidence of compliance. Untested behavior leaves an open obligation.

## Confirm the scope

Inspect `.gdcs.json` at the reviewed commit. Reconcile the module inventory
with the actual checkout and include all applicable profiles. Record the
reason for each profile decision. Inspect `testdata`, generated inputs,
vendored files and nested modules separately wherever the ordinary checks
leave a gap. Keep intentional counterexamples isolated from production code.

Compare each planned variant with the [behavior triggers](assurance.md).
Check offline writes, replay, delegated authentication and external
allocation even where the main program has no network listener. Verify
the additional review duties and each supported deployment configuration.
Preserve the original plan and independently review changes in scope.

Use the verified kit outside the checkout. For example, run preliminary
checks for a Go 1.26 module with both supported compilers. Preserve the
results under `gdcs-reports/` and collect the corresponding CI logs.
Copy the first result to protected storage before retrying.

```sh
GO_VERSION=1.26.12 "$GDCS_HOME/bin/gdcs" adopt
GO_VERSION=1.27.5 "$GDCS_HOME/bin/gdcs" adopt
```

Require both jobs to succeed where both compilers apply. A Go 1.27 module
requires 1.27.5. Compare the `summary.json` mode, compiler and module list
with the intended scope before relying on the results. Read the lint and
boundary findings alongside the source. A layout or cross-build job leaves
native testing open.

## Review checklist

- [ ] **SRC, FMT and IMP** — Check source bytes, module and file formatter choice,
  suffixes, excluded paths, generated markers and import changes. Compare
  regenerated files and preserve byte-sensitive fixtures.
- [ ] **NAM, DOC and API** — Verify units, ownership, zero values, concurrency
  promises, inspectable errors, partial results and compatibility with
  consumers. Review dependency construction and initialization.
- [ ] **CTL and ERR** — Trace unknown states, termination, assertion failure,
  error propagation, cleanup and process exit. Review panic-capable APIs and
  any recovery boundary in its own goroutine.
- [ ] **NUM and DAT** — Check intermediate arithmetic and conversion bounds.
  Exercise native width, aliasing, typed nil, empty values, indexing,
  malformed encodings, dynamically unhashable keys and capture semantics
  under each file's language version.
- [ ] **RES, CON and CTX** — Trace acquisition through release. Verify a
  bounded lifetime for every task, who observes completion, who closes
  channels and what interrupts blocked operations during shutdown. Include
  waits on pools, leases and callback completion. Verify publication and
  ownership of objects reachable through shared snapshots.
- [ ] **INP, SEC and NET** — Verify trust boundaries, authorization, decoding
  limits, secrets, peer authentication, redirects, retries and timeouts.
  Include valid prefixes followed by truncated or extra data. Test lost
  replies after commit, changed permissions and duplicate delivery. Check
  authoritative state and external effects after each adverse case.
- [ ] **SYS** — Identify each low-level boundary, its owner, the typed
  alternative considered, ABI and lifetime evidence and actual host tests.
  Review unsafe, cgo, assembly, reflection, callbacks and linker directives.
- [ ] **MEM** — Review allocation bounds, buffer retention, reuse and ownership.
  For sensitive workloads, reconcile planned IDs, phase targets, tolerances,
  aborted runs, replacement reasons and the hard or statistical budget. For
  every native adapter, reconcile its envelope and ledger with observed peaks.
- [ ] **DEP and TST** — Reconcile the shipped matrix with native tests, race
  runs, cross-builds, target tests and fuzzing. Record scanner time, database
  origin and identity, newly introduced dependencies and their provenance.
- [ ] **GOV** — Obtain independent review for changes to enforcement.
  Check every suppression and active decision for scope, evidence, approval,
  expiry, residual risk and continued operation of compensating controls.

Record open findings, each missing check, the release decision and its owner.
An unexecuted required check is incomplete. An unresolved blocking finding
prevents release.

## Critical operation review

Use [Integrity and continuity](resilience.md) and record one row per
operation and failure mode. Identify the authority, loss of trust or
capacity, forbidden effect, minimum permitted service, deadline, observed
history, recovery guard and owner. Challenge each result with a nearby
counterexample. A financial posting and a balance display may legitimately
choose different outcomes during the same outage.

- Could two successful operations violate a shared invariant? Check actual
  isolation, all writers and old owners resuming after replacement.
- Which resources and callbacks survive a cancellation or a reload?
  Account for their capacity before admitting more work.
- Can parsing, storage, export or a second decoder change the meaning
  of a validated value? Check each actual interpreter independently.
- Who resolves an uncertain external effect and who authorizes repair?
  Include duplicate attempts and interrupted compensation.
- Could the system pass the test by rejecting all work or omitting early
  losses? Recompute service from an independent record of eligible work.

## Decision register

Use [Business obligations](operations.md) to challenge the evidence
for a final result. For each applicable review, identify the independent
source of expected work, actual recipient, deadline and any unresolved
records. Exercise a legitimate outcome as well as a refusal. Distinguish
an optional trial from a finding against an existing directive.

Use the exact columns in `deviations.csv`. Keep one row per decision and
directive. Every column needs a value. Mark an inapplicable symbol or linter
diagnostic as `N/A` and explain the scope. Do not store confidential material
in this register.

- Give each row a unique ID such as `DEV-017`. Use the directive ID, repository
  and full lowercase hexadecimal commit ID of the reviewed code. Specify
  the smallest affected path, symbol, diagnostic and scope.
- Choose `deviation` only for a **Required** duty outside any promised
  claim prerequisites. Choose
  `false-positive` for demonstrated compliance when a tool disagrees.
  A **Mandatory** violation has no waiver. **Advisory** guidance needs no
  deviation. An advisory preference cannot by itself clear a blocking result.
- Record the rationale, alternatives, risk, compensating controls, evidence
  location, owner, independent approver and approval date. Reassess a changed
  revision or scope before inheriting a decision.
- Use UTC calendar dates in `YYYY-MM-DD` format. The expiry date is the first
  invalid day. A named review event such as `trigger:adapter replacement`
  requires explicit confirmation that the event has not occurred. Keep the
  row `active` only while valid. Retain superseded rows as `closed` for audit.
- For an approved suppression, name one linter, include the decision ID and
  explain the reason at the narrowest affected line. Reconcile code and
  register in both directions. Remove unnecessary suppressions.

From the reviewed standard checkout, use the maintenance command built from
the same revision. Omit `--deviations` and its path to check the supplied
register. This check also verifies that generated directive files are current.

```sh
gdcsdev generate --check --deviations /path/to/project/deviations.csv
```

The validator checks the register structure, IDs, eligibility, date logic
and distinct owner and approver strings. A human must check actual independence,
the identity and authority of the approver, event triggers, the evidence,
the revision, the match to suppressions and the residual risk.

## Release review

- Reconcile the signed matrix with actual roles, capabilities, claims, targets and delivery channels.
- Compare shipped and instrumented source sets. Explain each missing or substituted job.
- Preserve first attempts, failures and gaps together. Check validity windows and trust policy changes.
- Review the owner, quota, erasure policy and shutdown path of each retained buffer or mapping.
- Reproduce the workload on the approved runner. Check every peak and compare throughput with the declared floor.
- Reconcile the evidence packet, separate external control gaps and signed distribution inventory.
- Review the crosswalk scope independently of application findings.
- Check the product trace in both directions and verify deployment-specific components.
- Authenticate the evidence, runner and independent reviewer against the protected release policy.
- Distinguish hard limits from declared statistical targets. Reconcile every external adapter ledger.

For each requirement under GOV-09, identify the module, symbol, owner,
verification method and evidence record. Inspect the reverse trace for
unaccounted implementation paths. For example, a parser limit needs a
boundary case and a rejection case that leaves state unchanged. Verify
that both tests exercise the named implementation at the assessed revision.

Follow the [conformity guide](conformity.md) to collect a fresh signed
packet for each native combination. Reconcile the
[release matrix](aggregation.md) under independently supplied policy.
Inspect the actual arguments and observations behind hashes. Verify the
delivery artifact against its provenance and require a countersigned
decision from the final verification step. Neither a preliminary check nor
a prepared draft authorizes promotion. Preserve external control gaps and
apply any additional gates imposed by the adopting project.

For integrity, inspect each invariant, authoritative observation and fault
assumption. For readiness, review recovery drills and degraded operation.
Operational attainment also needs measured deployment windows. Confirm
eligibility, deadline, freshness, missing data, renewal and revocation.
An integrity violation cannot be charged against an availability budget.

## Earlier decisions

Keep v4.0.0 reports with their revision and kit. Manifests 3 and 4 support
preliminary checks only. Use manifest and packet format 5 for configuration
assessment and the signed v5 plan for release assessment. Follow the
[migration guide](migration.md) before renewing an old decision.

The 120 directive IDs from the 2.0 draft remain stable. GOV-02 is now
Mandatory because a waiver of the approval process could defeat independent
review. Review open decisions before relying on them. DAT-06 now explicitly
includes indexing, with a partial off-by-one check. NET-04 includes a partial
destination diagnostic. Both still require human review. Check formatter
selection for each module before accepting any mass formatting change.

For decisions predating the numbered directives, replace the former group
label with the exact current identifier after review. The old B labels in
this table denote policy groups. The experiment index uses a separate
numbering scheme.

| Former group | Current chapters |
|---|---|
| F01 | SRC, FMT, IMP |
| S01–S03 | NAM, DOC, IMP, CTL |
| C01–C02 | CTL, DOC |
| E01–E02 | ERR |
| D01–D02 | NUM, DAT, ERR |
| L01–L02 | RES, CON, CTX |
| B01–B02 | SYS, SEC, INP, NET |
| W01 | GOV |
