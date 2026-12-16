<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go change review

Record the full commit ID, repository, standard version, author, reviewer,
modules, platform, build tags, cgo setting, tool versions and retained CI
evidence. A change in build inputs or revision can invalidate earlier evidence.

For each applicable directive, record the ID, outcome, evidence and any linked
decision. Mark the outcome as conforming, approved deviation, unresolved or
inapplicable. Explain each inapplicable item. A false positive still needs
evidence of conformity. Distinguish untested behavior from inapplicable behavior.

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

From the checked-out standard, run the command below with the publishing
dependencies installed. Omit the final option to check the supplied register.

```sh
python3 tools/generate.py --check --deviations /path/to/project/deviations.csv
```

The validator checks the register structure, IDs, eligibility, date logic
and distinct owner and approver strings. A human must check actual independence,
the identity and authority of the approver, event triggers, the evidence,
the revision, the match to suppressions and the residual risk.

## Third edition release review

- Compare the actual interfaces, target matrix and delivery channels against the declared profiles.
- Review the owner, quota, erasure policy and shutdown path of each retained buffer or mapping.
- Reproduce the workload on the approved runner. Check every peak and compare throughput with the declared floor.
- Reconcile the evidence packet, separate external control gaps and signed distribution inventory.
- Review the crosswalk scope independently of application findings.
- Check the product trace in both directions and verify deployment-specific components.
- Authenticate the evidence, runner and independent reviewer against the protected release policy.
- Distinguish hard limits from declared statistical targets. Reconcile every external adapter ledger.

## Migration from the draft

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
