<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# C standards crosswalk and migration from GDCS 2.0.1

GDCS {{.Audit.Version}} · B13 source audit

Start with a GDCS identifier in the migration table or a C provision in an edition table. Read each rationale as an engineering comparison. Only GDCS defines the Go obligation. Neither the number of links nor a passing test establishes compliance with a C standard.

## What changes in Go

- **Readability.** BARR-C 1.3.b and 3.5.a lead to different concrete choices in Go. The opening brace stays on the header line to avoid [automatic semicolon insertion](https://go.dev/ref/spec#Semicolons). Editors retain the tabs emitted by gofmt.
- **Correctness.** CERT INT30-C and INT32-C converge on NUM-03. A wrapped length can invalidate a size check even when the language defines the arithmetic result. Check the product before adding overhead or converting to int.
- **Resources.** MISRA D4.12 motivates predictable resource use. A Go allocation limit must account for concurrent requests and retained buffers. Moving bytes outside the Go heap adds a separate quota and a deterministic release obligation under MEM-11–13.
- **Control flow.** The [2025 change note]({{.Source.disapplied}}) identifies R15.5 as disapplied. Go guard returns remain compatible with explicit cleanup on all paths.
- **Concurrency.** R22.16 illustrates a boundary between models. Go allows [another goroutine to release a mutex](https://pkg.go.dev/sync#Mutex.Unlock). Review how the responsibility transfers and what happens if work is cancelled.

### An unresolved evaluation-order hazard

Consider a parser that records its current offset while consuming a field. If `p.take()` updates `p.offset`, this single statement can record either offset.

```go
start, field := p.offset, p.take()
```

The [Go evaluation order rules](https://go.dev/ref/spec#Order_of_evaluation) do not order this ordinary read against the call. Split the operations when the pre-call value matters.

```go
start := p.offset
field := p.take()
```

Both forms can be race-free. A passing test on one compiler cannot settle this question. CTL-07 requires a review of all permitted orderings.

## B13 experiment

**Hypothesis.** Every provision in the selected editions can receive one explicit disposition, including an open gap. Every GDCS 2.0.1 ID can be traced into this edition.

**Method.** Identify the hazard, decide which Go mechanism changes it and record the remaining check or gap. Count lettered BARR-C provisions, published CERT rule IDs and identifiers in the [MISRA publisher edition]({{.Source.url}}). Compare public topic indexes from [Perforce]({{.Source.corroboration}}) and [MathWorks]({{.Source.second_index}}). No licensed wording is included.

**Private comparison · 16 December 2026.** OpenAI Codex performed the local comparison authorized by the maintainer. Two PDF readers located the body and summary identifiers. Normalized topic checks matched 208 entries to both public indexes, 11 to Perforce alone and four to MathWorks alone. We used the publisher inventory for active status and reviewed the proposed Go targets, scope and rationales, including conditional obligations and the inactive entry. Source categories and exceptions do not transfer automatically. This was an AI-assisted engineering review. It provides neither independent approval nor a clause-by-clause equivalence finding.

**v4 scope.** The command labels changed. The two affected DEP-01 relationships were rechecked against the licensed copy, with no change to applicability, obligations or source relationships. The previous receipt remains in the signed v3.1.0 tree.

**v5 scope.** A check of the licensed copy confirmed the source fingerprint and all 223 recorded identifiers. RC1 reviewed 49 affected relationships to 23 revised entries. RC3 retained the mappings after checking 34 source entries related to 18 revised directives. The signed v4.0.0 tree holds the prior receipt. This targeted review carries forward the original comparison. It provides no independent approval.

**Changes since v3.0.0-rc.1.** Review identified six further gaps alongside 18 published ones. Twenty-two now have Go adaptations and two have boundary-specific mappings. Advisory targets remain advisory. Separate controls test register integrity, access to real hosts and actual program behavior.

**Procedure and expectation.** Run `gdcsdev generate --check` and `gdcsdev lineage --check` at the repository root. Expect the sorted ID fingerprints to match, every target to resolve, every rationale to be present and every malformed in-memory control to fail. To verify the frozen baseline, run `git show v2.0.1:docs/directives.json > build/v2.json` after creating build/ and then `gdcsdev lineage --check --baseline build/v2.json`.

**Result.** Of {{.Rows}} provisions, {{.Mapped}} link to {{.Audit.Linked}} distinct GDCS IDs. The others record exclusions or gaps. The checker rejected {{len .Audit.Rejected}} mutations covering missing, duplicate and changed IDs, undeclared targets, empty reasons, inconsistent links and unsupported dispositions.

Edition | Direct | Adapted | Boundary-specific | Inapplicable | Gap | Total
--- | ---: | ---: | ---: | ---: | ---: | ---:
{{range .Totals}}{{.}}
{{end}}
**Conclusion and limits.** The selected inventories reconcile with {{len .Gaps}} unmapped gaps. An adaptation can intentionally have a narrower scope. This structural audit cannot determine semantic equivalence, find errors in the source index, prove program behavior or replace independent review. It requires no Go runtime.

## Reading the relationships

- **Direct** indicates a shared objective with an explicit GDCS obligation.
- **Adapted** changes scope, mechanism or convention to fit Go.
- **Boundary-specific** applies when a native adapter, unsafe operation or foreign ABI is involved.
- **Inapplicable** covers unavailable constructs, language guarantees and intentionally excluded conventions.
- **Gap** records an issue without a sufficiently specific GDCS obligation.

{{if .Gaps}}## Open questions

Edition | Provision | Issue to review
--- | --- | ---
{{range .Gaps}}{{.Source}} | {{.ID}} | {{.Rationale}}
{{end}}{{end}}
## Migration by GDCS identifier

The audit found {{.Audit.Actions.Retained}} unchanged obligations, {{.Audit.Actions.Revised}} revised and {{.Audit.Actions.New}} new. The comparison covers {{.Fields}}. New profile, analysis and risk metadata require separate review. A dash in the source column means no analogy was selected. These directives retain their own Go or security rationale.

For DEP-01 include the pinned gdcscheck in the tool inventory. Re-evaluate applicable profiles and collect evidence for new obligations before transferring old decisions. An identifier retained across editions does not renew an approval.

GDCS | Change | Level | Profiles | C provisions
--- | --- | --- | --- | ---
