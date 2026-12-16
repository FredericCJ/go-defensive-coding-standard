<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go change review

Record the full commit ID, repository, GDCS edition, author, reviewer,
modules, platform, build tags, cgo setting, tool versions and retained CI
evidence. A change in build inputs or revision can invalidate earlier evidence.

For each applicable directive, record the ID, outcome, evidence and any linked
decision. Mark the outcome as conforming, approved deviation, unresolved or
inapplicable. Explain each inapplicable item. A false positive still needs
evidence of conformity. Distinguish untested behavior from inapplicable behavior.

## Confirm the scope

Inspect `.gdcs.json` at the reviewed commit. Reconcile the module inventory
with the actual checkout and include all applicable profiles. Record the
reason for each profile decision. Inspect `testdata`, generated inputs,
vendored files and nested modules separately wherever the ordinary checks
leave a gap. Keep intentional counterexamples isolated from production code.

Use the verified kit outside the checkout. For example, run preliminary
checks for a Go 1.26 module with both supported compilers. Preserve the
results under `gdcs-reports/` and collect the corresponding CI logs.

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

- [ ] **SRC, FMT and IMP** — Check source bytes, formatter choice per module,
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
  malformed encodings and capture semantics under the module language.
- [ ] **RES, CON and CTX** — Trace acquisition through release. Verify a
  bounded lifetime for every task, who observes completion, who closes
  channels and what interrupts blocked operations during shutdown.
- [ ] **INP, SEC and NET** — Verify trust boundaries, authorization, decoding
  limits, secrets, peer authentication, redirects, retries and timeouts.
  Include rejection tests and verify the resulting state.
- [ ] **SYS** — Identify each low-level boundary, its owner, the typed
  alternative considered, ABI and lifetime evidence and actual host tests.
  Review unsafe, cgo, assembly, reflection, callbacks and linker directives.
- [ ] **MEM** — Review allocation bounds, buffer retention, reuse and ownership.
  For sensitive workloads, verify the measurement protocol and budget. For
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

## Decision register

Use the exact columns in `deviations.csv`. Keep one row per decision and
directive. Every column needs a value. Mark an inapplicable symbol or linter
diagnostic as `N/A` and explain the scope. Do not store confidential material
in this register.

- Give each row a unique ID such as `DEV-017`. Use the directive ID, repository
  and full lowercase hexadecimal commit ID of the reviewed code. Specify
  the smallest affected path, symbol, diagnostic and scope.
- Choose `deviation` only for a **Required** directive. Choose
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

- Compare the actual interfaces, target matrix and delivery channels against the declared profiles.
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
packet for each native combination. A preliminary `checks` result cannot
replace this evidence. Verify the artifact against its provenance and
record who authorized promotion. Keep the separate security gap report
and resolve any additional gates imposed by the adopting project.

## Earlier decisions

For v4.0.0-rc.1, retain old reports unchanged and bind new decisions to
the native Go checker and its actual input hashes. Manifest version 3
supports preliminary checks only. Use manifest and packet format 4 for
the full release assessment.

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
