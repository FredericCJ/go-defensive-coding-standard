<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# C standards crosswalk and migration from GDCS 2.0.1

GDCS 5.0.0-rc.4 · B13 source audit

Start with a GDCS identifier in the migration table or a C provision in an edition table. Read each rationale as an engineering comparison. Only GDCS defines the Go obligation. Neither the number of links nor a passing test establishes compliance with a C standard.

## What changes in Go

- **Readability.** BARR-C 1.3.b and 3.5.a lead to different concrete choices in Go. The opening brace stays on the header line to avoid [automatic semicolon insertion](https://go.dev/ref/spec#Semicolons). Editors retain the tabs emitted by gofmt.
- **Correctness.** CERT INT30-C and INT32-C converge on NUM-03. A wrapped length can invalidate a size check even when the language defines the arithmetic result. Check the product before adding overhead or converting to int.
- **Resources.** MISRA D4.12 motivates predictable resource use. A Go allocation limit must account for concurrent requests and retained buffers. Moving bytes outside the Go heap adds a separate quota and a deterministic release obligation under MEM-11–13.
- **Control flow.** The [2025 change note](https://www.perforce.com/blog/sca/misra-c-2025) identifies R15.5 as disapplied. Go guard returns remain compatible with explicit cleanup on all paths.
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

**Method.** Identify the hazard, decide which Go mechanism changes it and record the remaining check or gap. Count lettered BARR-C provisions, published CERT rule IDs and identifiers in the [MISRA publisher edition](https://misra.org.uk/product/misra-c2025/). Compare public topic indexes from [Perforce](https://help.perforce.com/qac/enforcement/doc/MISRA_MC25CM.html) and [MathWorks](https://nl.mathworks.com/help/bugfinder/misra-c-2025-reference.html). No licensed wording is included.

**Private comparison · 16 December 2026.** OpenAI Codex performed the local comparison authorized by the maintainer. Two PDF readers located the body and summary identifiers. Normalized topic checks matched 208 entries to both public indexes, 11 to Perforce alone and four to MathWorks alone. We used the publisher inventory for active status and reviewed the proposed Go targets, scope and rationales, including conditional obligations and the inactive entry. Source categories and exceptions do not transfer automatically. This was an AI-assisted engineering review. It provides neither independent approval nor a clause-by-clause equivalence finding.

**v4 scope.** The command labels changed. The two affected DEP-01 relationships were rechecked against the licensed copy, with no change to applicability, obligations or source relationships. The previous receipt remains in the signed v3.1.0 tree.

**v5 scope.** A check of the licensed copy confirmed the source fingerprint and all 223 recorded identifiers. RC1 reviewed 49 affected relationships to 23 revised entries. RC3 retained the mappings after checking 34 source entries related to 18 revised directives. The signed v4.0.0 tree holds the prior receipt. This targeted review carries forward the original comparison. It provides no independent approval.

**Changes since v3.0.0-rc.1.** Review identified six further gaps alongside 18 published ones. Twenty-two now have Go adaptations and two have boundary-specific mappings. Advisory targets remain advisory. Separate controls test register integrity, access to real hosts and actual program behavior.

**Procedure and expectation.** Run `gdcsdev generate --check` and `gdcsdev lineage --check` at the repository root. Expect the sorted ID fingerprints to match, every target to resolve, every rationale to be present and every malformed in-memory control to fail. To verify the frozen baseline, run `git show v2.0.1:docs/directives.json > build/v2.json` after creating build/ and then `gdcsdev lineage --check --baseline build/v2.json`.

**Result.** Of 465 provisions, 357 link to 113 distinct GDCS IDs. The others record exclusions or gaps. The checker rejected 8 mutations covering missing, duplicate and changed IDs, undeclared targets, empty reasons, inconsistent links and unsupported dispositions.

Edition | Direct | Adapted | Boundary-specific | Inapplicable | Gap | Total
--- | ---: | ---: | ---: | ---: | ---: | ---:
BARR-C:2018 | 17 | 97 | 4 | 25 | 0 | 143
CERT-C:2016 | 23 | 37 | 26 | 13 | 0 | 99
MISRA-C:2025 | 13 | 104 | 36 | 70 | 0 | 223

**Conclusion and limits.** The selected inventories reconcile with 0 unmapped gaps. An adaptation can intentionally have a narrower scope. This structural audit cannot determine semantic equivalence, find errors in the source index, prove program behavior or replace independent review. It requires no Go runtime.

## Reading the relationships

- **Direct** indicates a shared objective with an explicit GDCS obligation.
- **Adapted** changes scope, mechanism or convention to fit Go.
- **Boundary-specific** applies when a native adapter, unsafe operation or foreign ABI is involved.
- **Inapplicable** covers unavailable constructs, language guarantees and intentionally excluded conventions.
- **Gap** records an issue without a sufficiently specific GDCS obligation.


## Migration by GDCS identifier

The audit found 80 unchanged obligations, 40 revised and 45 new. The comparison covers id, level, verification, requirement, applicability, checks, deviations. New profile, analysis and risk metadata require separate review. A dash in the source column means no analogy was selected. These directives retain their own Go or security rationale.

For DEP-01 include the pinned gdcscheck in the tool inventory. Re-evaluate applicable profiles and collect evidence for new obligations before transferring old decisions. An identifier retained across editions does not renew an approval.

GDCS | Change | Level | Profiles | C provisions
--- | --- | --- | --- | ---
SRC-01 | retained | Mandatory | baseline | BARR-C:2018 3.6.b
SRC-02 | retained | Mandatory | baseline | BARR-C:2018 3.3.c, BARR-C:2018 3.6.a
SRC-03 | retained | Required | baseline | BARR-C:2018 3.2.a, BARR-C:2018 3.2.b, BARR-C:2018 3.4.a, BARR-C:2018 3.5.a
SRC-04 | retained | Required | baseline | BARR-C:2018 3.4.a, BARR-C:2018 3.5.a
SRC-05 | retained | Required | baseline | BARR-C:2018 3.6.b
SRC-06 | retained | Advisory | baseline | BARR-C:2018 1.2.a, BARR-C:2018 3.4.c, BARR-C:2018 6.1.d
FMT-01 | revised | Mandatory | baseline | BARR-C:2018 3.2.a, BARR-C:2018 3.2.b, BARR-C:2018 3.2.c
FMT-02 | retained | Mandatory | baseline | BARR-C:2018 1.3.a, BARR-C:2018 1.3.b
FMT-03 | retained | Mandatory | baseline | BARR-C:2018 1.3.a, BARR-C:2018 1.3.b
FMT-04 | retained | Required | baseline | BARR-C:2018 3.1.a, BARR-C:2018 3.1.b, BARR-C:2018 3.1.c, BARR-C:2018 3.1.d, BARR-C:2018 3.1.e, BARR-C:2018 3.1.g, BARR-C:2018 3.1.h, BARR-C:2018 3.1.i, BARR-C:2018 3.1.j, BARR-C:2018 3.1.k, BARR-C:2018 3.1.l, BARR-C:2018 3.2.c, BARR-C:2018 3.4.b, BARR-C:2018 8.3.a
FMT-05 | retained | Required | baseline | BARR-C:2018 1.4.a, BARR-C:2018 1.4.b, BARR-C:2018 3.1.l, BARR-C:2018 3.1.m, BARR-C:2018 3.3.a, BARR-C:2018 3.3.b, MISRA-C:2025 R12.1
FMT-06 | retained | Required | baseline | BARR-C:2018 3.1.k, BARR-C:2018 3.4.c
IMP-01 | retained | Required | baseline | BARR-C:2018 4.1.a, BARR-C:2018 4.1.b
IMP-02 | retained | Required | baseline | BARR-C:2018 4.1.a, BARR-C:2018 4.1.d, BARR-C:2018 5.1.c, BARR-C:2018 6.1.h, BARR-C:2018 6.1.i
IMP-03 | retained | Required | baseline | BARR-C:2018 4.3.d, BARR-C:2018 4.3.e, MISRA-C:2025 R20.1
IMP-04 | retained | Required | baseline | BARR-C:2018 4.3.e, MISRA-C:2025 R5.1
IMP-05 | retained | Required | baseline | —
IMP-06 | revised | Required | baseline | BARR-C:2018 4.4.a
NAM-01 | retained | Required | baseline | BARR-C:2018 1.5.a, BARR-C:2018 1.8.a, BARR-C:2018 5.1.a, BARR-C:2018 6.1.c, BARR-C:2018 6.1.e, BARR-C:2018 6.1.g, BARR-C:2018 6.2.e, BARR-C:2018 7.1.c, BARR-C:2018 7.1.f, BARR-C:2018 7.1.h
NAM-02 | retained | Required | baseline | BARR-C:2018 1.5.a, BARR-C:2018 6.1.d, BARR-C:2018 6.2.f, BARR-C:2018 7.1.d, BARR-C:2018 7.1.e, BARR-C:2018 7.1.g, BARR-C:2018 7.1.i, BARR-C:2018 7.1.k, BARR-C:2018 7.1.l, BARR-C:2018 7.1.m, BARR-C:2018 7.1.n, MISRA-C:2025 R8.1, MISRA-C:2025 R8.2
NAM-03 | retained | Required | baseline | BARR-C:2018 6.1.b, BARR-C:2018 7.1.b, CERT-C:2016 DCL37-C, MISRA-C:2025 R5.1, MISRA-C:2025 R5.3, MISRA-C:2025 R5.6, MISRA-C:2025 R5.10
NAM-04 | retained | Required | baseline | —
NAM-05 | retained | Required | baseline | —
NAM-06 | revised | Advisory | baseline | BARR-C:2018 1.8.b, BARR-C:2018 4.3.b, BARR-C:2018 5.1.b, BARR-C:2018 7.1.g, BARR-C:2018 7.2.b, BARR-C:2018 7.2.c, BARR-C:2018 8.4.a, MISRA-C:2025 R7.2, MISRA-C:2025 R8.1, MISRA-C:2025 R8.9
DOC-01 | retained | Required | baseline | BARR-C:2018 2.1.a, BARR-C:2018 2.2.a, BARR-C:2018 2.2.h, BARR-C:2018 6.1.h, BARR-C:2018 6.2.d
DOC-02 | revised | Required | baseline | BARR-C:2018 2.2.g, BARR-C:2018 6.2.f, CERT-C:2016 EXP34-C, CERT-C:2016 CON33-C, MISRA-C:2025 D4.11, MISRA-C:2025 R8.2, MISRA-C:2025 R17.11
DOC-03 | retained | Advisory | baseline | BARR-C:2018 1.6.a, BARR-C:2018 2.1.c, BARR-C:2018 2.2.b, BARR-C:2018 2.2.c, BARR-C:2018 2.2.d, BARR-C:2018 2.2.e, BARR-C:2018 2.2.g, BARR-C:2018 2.2.i, MISRA-C:2025 D4.4, MISRA-C:2025 R2.2
DOC-04 | retained | Required | baseline | BARR-C:2018 1.1.c, BARR-C:2018 2.1.a, BARR-C:2018 2.1.b, BARR-C:2018 2.1.c, MISRA-C:2025 D1.2, MISRA-C:2025 R20.8, MISRA-C:2025 R20.13
DOC-05 | retained | Required | baseline | BARR-C:2018 2.2.h
DOC-06 | revised | Required | baseline | MISRA-C:2025 R1.5
DOC-07 | new | Advisory | baseline | BARR-C:2018 1.5.b
DOC-08 | new | Required | baseline | BARR-C:2018 2.2.f
API-01 | retained | Required | baseline | BARR-C:2018 4.2.c, BARR-C:2018 4.2.d, MISRA-C:2025 D4.8, MISRA-C:2025 R8.7
API-02 | retained | Required | baseline | BARR-C:2018 7.2.a, CERT-C:2016 EXP33-C, MISRA-C:2025 R9.1, MISRA-C:2025 R9.3, MISRA-C:2025 R9.7, MISRA-C:2025 R22.14
API-03 | revised | Required | baseline | BARR-C:2018 4.3.b, BARR-C:2018 7.2.c, MISRA-C:2025 R13.1
API-04 | retained | Required | baseline | BARR-C:2018 1.8.a, BARR-C:2018 4.2.c, BARR-C:2018 7.1.j, BARR-C:2018 7.2.c, MISRA-C:2025 D4.8, MISRA-C:2025 R8.7, MISRA-C:2025 R8.9
API-05 | retained | Required | baseline | MISRA-C:2025 R22.12
API-06 | revised | Advisory | baseline | MISRA-C:2025 R23.4
API-07 | new | Required | baseline | MISRA-C:2025 R2.7, MISRA-C:2025 R8.2
CTL-01 | retained | Required | baseline | BARR-C:2018 1.7.d, BARR-C:2018 6.2.c, BARR-C:2018 8.2.a, BARR-C:2018 8.2.b, BARR-C:2018 8.2.d, BARR-C:2018 8.4.d, CERT-C:2016 MSC37-C, MISRA-C:2025 R2.1, MISRA-C:2025 R2.2, MISRA-C:2025 R2.3, MISRA-C:2025 R2.8, MISRA-C:2025 R14.3, MISRA-C:2025 R15.7, MISRA-C:2025 R17.4
CTL-02 | retained | Required | baseline | BARR-C:2018 1.7.c, BARR-C:2018 8.3.c, BARR-C:2018 8.5.a, MISRA-C:2025 R15.1, MISRA-C:2025 R15.2, MISRA-C:2025 R15.3, MISRA-C:2025 R15.4, MISRA-C:2025 R16.1, MISRA-C:2025 R16.3
CTL-03 | retained | Required | baseline | BARR-C:2018 8.2.d, BARR-C:2018 8.3.b, MISRA-C:2025 R8.12, MISRA-C:2025 R16.1, MISRA-C:2025 R16.4
CTL-04 | revised | Required | baseline | BARR-C:2018 8.4.c, CERT-C:2016 FLP30-C, MISRA-C:2025 R14.1, MISRA-C:2025 R14.2, MISRA-C:2025 R14.3, MISRA-C:2025 R15.4, MISRA-C:2025 R17.2, MISRA-C:2025 R17.11
CTL-05 | retained | Required | baseline | BARR-C:2018 8.5.b, MISRA-C:2025 D4.1, MISRA-C:2025 R21.4
CTL-06 | retained | Required | baseline | BARR-C:2018 8.5.b, CERT-C:2016 ENV32-C, MISRA-C:2025 R21.8
CTL-07 | new | Required | baseline | CERT-C:2016 EXP30-C, MISRA-C:2025 R1.3, MISRA-C:2025 R13.1, MISRA-C:2025 R13.2
CTL-08 | new | Required | baseline | CERT-C:2016 EXP44-C, MISRA-C:2025 R13.5, MISRA-C:2025 R13.6
CTL-09 | new | Advisory | baseline | MISRA-C:2025 R16.5, MISRA-C:2025 R16.6
ERR-01 | retained | Required | baseline | CERT-C:2016 ERR33-C, MISRA-C:2025 D4.7, MISRA-C:2025 R17.7, MISRA-C:2025 R21.7, MISRA-C:2025 R22.9
ERR-02 | retained | Required | baseline | —
ERR-03 | revised | Required | baseline | CERT-C:2016 ERR33-C
ERR-04 | retained | Required | baseline | —
ERR-05 | retained | Required | baseline | —
ERR-06 | retained | Required | baseline | —
NUM-01 | retained | Required | baseline | BARR-C:2018 5.1.b, BARR-C:2018 5.2.a, BARR-C:2018 5.2.b, BARR-C:2018 5.3.b, CERT-C:2016 INT35-C, MISRA-C:2025 D4.6, MISRA-C:2025 R6.2, MISRA-C:2025 R7.2, MISRA-C:2025 R8.1, MISRA-C:2025 R10.1, MISRA-C:2025 R10.3
NUM-02 | retained | Required | baseline | BARR-C:2018 1.6.a, BARR-C:2018 5.3.c, CERT-C:2016 INT31-C, CERT-C:2016 STR34-C, CERT-C:2016 STR37-C, MISRA-C:2025 R10.1, MISRA-C:2025 R10.3, MISRA-C:2025 R10.4, MISRA-C:2025 R10.5, MISRA-C:2025 R10.8, MISRA-C:2025 R21.13, MISRA-C:2025 R21.18
NUM-03 | retained | Required | baseline | CERT-C:2016 INT30-C, CERT-C:2016 INT32-C, CERT-C:2016 ARR39-C, CERT-C:2016 MEM35-C, MISRA-C:2025 R10.6, MISRA-C:2025 R10.7, MISRA-C:2025 R10.8, MISRA-C:2025 R12.4
NUM-04 | retained | Required | baseline | BARR-C:2018 5.3.a, BARR-C:2018 5.3.b, CERT-C:2016 INT33-C, CERT-C:2016 INT34-C, MISRA-C:2025 R12.2
NUM-05 | revised | Required | baseline | BARR-C:2018 5.4.a, BARR-C:2018 5.4.b, CERT-C:2016 FLP30-C, CERT-C:2016 FLP32-C, CERT-C:2016 FLP34-C, CERT-C:2016 FLP36-C, CERT-C:2016 FLP37-C, MISRA-C:2025 D4.15, MISRA-C:2025 R10.5, MISRA-C:2025 R14.1
NUM-06 | revised | Required | baseline | CERT-C:2016 MSC33-C, MISRA-C:2025 R21.10
NUM-07 | new | Required | baseline | MISRA-C:2025 R7.1
DAT-01 | retained | Required | baseline | BARR-C:2018 5.2.c, CERT-C:2016 STR31-C, CERT-C:2016 STR34-C, CERT-C:2016 STR38-C, MISRA-C:2025 R10.2
DAT-02 | retained | Required | baseline | MISRA-C:2025 R17.1, MISRA-C:2025 R17.7
DAT-03 | revised | Required | baseline | BARR-C:2018 1.8.b, CERT-C:2016 DCL30-C, CERT-C:2016 EXP35-C, CERT-C:2016 EXP43-C, CERT-C:2016 ENV34-C, MISRA-C:2025 R8.13, MISRA-C:2025 R8.14, MISRA-C:2025 R17.8, MISRA-C:2025 R19.1, MISRA-C:2025 R21.15, MISRA-C:2025 R21.20
DAT-04 | revised | Required | baseline | BARR-C:2018 7.2.a, MISRA-C:2025 R9.1
DAT-05 | retained | Required | baseline | —
DAT-06 | retained | Required | baseline | CERT-C:2016 ARR30-C, MISRA-C:2025 R17.5
DAT-07 | new | Required | baseline | CERT-C:2016 FLP37-C, MISRA-C:2025 R21.14, MISRA-C:2025 R21.16
RES-01 | revised | Required | baseline | BARR-C:2018 6.2.c, CERT-C:2016 EXP34-C, CERT-C:2016 FIO42-C, CERT-C:2016 FIO46-C, MISRA-C:2025 D4.13, MISRA-C:2025 R22.1, MISRA-C:2025 R22.6
RES-02 | retained | Required | baseline | CERT-C:2016 FIO42-C, MISRA-C:2025 D4.13
RES-03 | retained | Required | baseline | CERT-C:2016 FIO39-C, MISRA-C:2025 D4.13, MISRA-C:2025 R21.6
RES-04 | retained | Required | baseline | CERT-C:2016 FIO34-C, CERT-C:2016 FIO37-C, CERT-C:2016 FIO40-C, MISRA-C:2025 R21.6, MISRA-C:2025 R22.7
RES-05 | revised | Required | baseline | MISRA-C:2025 D4.13
RES-06 | retained | Required | baseline | CERT-C:2016 CON41-C
RES-07 | new | Required | baseline | CERT-C:2016 FIO32-C, MISRA-C:2025 R22.4
RES-08 | new | Required | baseline | MISRA-C:2025 R22.3, MISRA-C:2025 R22.6
CON-01 | revised | Mandatory | baseline | BARR-C:2018 1.8.c, CERT-C:2016 SIG31-C, CERT-C:2016 CON32-C, CERT-C:2016 CON33-C, MISRA-C:2025 D5.1, MISRA-C:2025 R1.3, MISRA-C:2025 R21.25
CON-02 | revised | Required | baseline | CERT-C:2016 CON31-C, CERT-C:2016 CON35-C, CERT-C:2016 CON38-C, MISRA-C:2025 D5.2, MISRA-C:2025 R22.12, MISRA-C:2025 R22.14, MISRA-C:2025 R22.16, MISRA-C:2025 R22.17, MISRA-C:2025 R22.18
CON-03 | revised | Required | baseline | BARR-C:2018 6.4.a, CERT-C:2016 CON39-C, MISRA-C:2025 D5.3, MISRA-C:2025 R22.11
CON-04 | retained | Required | baseline | —
CON-05 | revised | Required | baseline | BARR-C:2018 1.8.c, CERT-C:2016 CON32-C, CERT-C:2016 CON40-C, MISRA-C:2025 R9.7, MISRA-C:2025 R11.8, MISRA-C:2025 R12.6, MISRA-C:2025 R21.25
CON-06 | revised | Required | baseline | BARR-C:2018 8.4.d, CERT-C:2016 CON36-C, CERT-C:2016 CON38-C, CERT-C:2016 CON41-C, MISRA-C:2025 D5.2, MISRA-C:2025 D5.3
CON-07 | new | Required | baseline | CERT-C:2016 CON36-C, CERT-C:2016 CON38-C, MISRA-C:2025 R22.15, MISRA-C:2025 R22.17, MISRA-C:2025 R22.19
CTX-01 | retained | Required | baseline | —
CTX-02 | retained | Required | baseline | —
CTX-03 | retained | Required | baseline | —
CTX-04 | retained | Required | baseline | —
CTX-05 | revised | Required | baseline | MISRA-C:2025 D5.2, MISRA-C:2025 R17.11
CTX-06 | revised | Required | baseline | BARR-C:2018 6.4.a, CERT-C:2016 ENV32-C, CERT-C:2016 CON31-C, CERT-C:2016 CON34-C, CERT-C:2016 CON39-C, MISRA-C:2025 D5.3, MISRA-C:2025 R22.11, MISRA-C:2025 R22.13, MISRA-C:2025 R22.15
INP-01 | revised | Required | baseline | CERT-C:2016 MSC33-C, MISRA-C:2025 D4.11, MISRA-C:2025 D4.14, MISRA-C:2025 R21.7
INP-02 | revised | Required | baseline | CERT-C:2016 ARR32-C, CERT-C:2016 STR31-C, MISRA-C:2025 R17.5, MISRA-C:2025 R18.7, MISRA-C:2025 R21.18
INP-03 | revised | Required | baseline | —
INP-04 | revised | Required | baseline | BARR-C:2018 5.3.a, BARR-C:2018 5.5.a, BARR-C:2018 5.5.b, CERT-C:2016 DCL39-C, CERT-C:2016 EXP42-C, MISRA-C:2025 R6.1, MISRA-C:2025 R6.2, MISRA-C:2025 R19.2
INP-05 | retained | Required | baseline | CERT-C:2016 FIO32-C, CERT-C:2016 FIO45-C
INP-06 | revised | Required | baseline | CERT-C:2016 FIO37-C, MISRA-C:2025 D4.1
SEC-01 | revised | Mandatory | baseline | —
SEC-02 | retained | Mandatory | baseline | —
SEC-03 | retained | Required | baseline | CERT-C:2016 MSC30-C, CERT-C:2016 MSC32-C, MISRA-C:2025 R21.24
SEC-04 | revised | Required | baseline | CERT-C:2016 ENV33-C, MISRA-C:2025 R21.21
SEC-05 | revised | Required | baseline | CERT-C:2016 FIO30-C
SEC-06 | retained | Required | baseline | BARR-C:2018 2.1.b, BARR-C:2018 3.6.b, MISRA-C:2025 D4.5, MISRA-C:2025 R3.1
SEC-07 | new | Required | service | —
SEC-08 | new | Mandatory | service | —
SEC-09 | new | Mandatory | service | —
SEC-10 | new | Required | service | —
SEC-11 | new | Required | service | CERT-C:2016 DCL39-C
SEC-12 | new | Required | service | —
SEC-13 | new | Required | service | —
SEC-14 | new | Required | service | —
NET-01 | retained | Required | baseline | —
NET-02 | revised | Mandatory | baseline | —
NET-03 | retained | Required | baseline | —
NET-04 | retained | Required | baseline | —
NET-05 | revised | Required | baseline | —
NET-06 | retained | Required | baseline | —
NET-07 | new | Required | service | —
NET-08 | new | Required | service | —
NET-09 | new | Required | service | —
SYS-01 | retained | Required | baseline | CERT-C:2016 EXP39-C, MISRA-C:2025 R11.3, MISRA-C:2025 R11.4, MISRA-C:2025 R11.5, MISRA-C:2025 R11.6, MISRA-C:2025 R18.4, MISRA-C:2025 R19.2
SYS-02 | retained | Mandatory | baseline | CERT-C:2016 DCL30-C, CERT-C:2016 EXP36-C, CERT-C:2016 EXP39-C, CERT-C:2016 INT36-C, CERT-C:2016 ARR30-C, CERT-C:2016 ARR36-C, CERT-C:2016 ARR37-C, CERT-C:2016 ARR38-C, CERT-C:2016 ARR39-C, CERT-C:2016 MEM36-C, MISRA-C:2025 R1.3, MISRA-C:2025 R8.15, MISRA-C:2025 R11.3, MISRA-C:2025 R11.4, MISRA-C:2025 R11.5, MISRA-C:2025 R11.6, MISRA-C:2025 R18.1, MISRA-C:2025 R18.2, MISRA-C:2025 R18.4, MISRA-C:2025 R18.6, MISRA-C:2025 R18.7, MISRA-C:2025 R21.15, MISRA-C:2025 R21.17, MISRA-C:2025 R21.18
SYS-03 | retained | Required | baseline | BARR-C:2018 1.1.b, BARR-C:2018 1.1.c, BARR-C:2018 1.8.c, BARR-C:2018 6.5.a, BARR-C:2018 6.5.c, BARR-C:2018 6.5.d, CERT-C:2016 DCL36-C, CERT-C:2016 DCL38-C, CERT-C:2016 DCL40-C, CERT-C:2016 EXP32-C, CERT-C:2016 EXP37-C, CERT-C:2016 EXP43-C, CERT-C:2016 ARR38-C, CERT-C:2016 STR32-C, CERT-C:2016 STR37-C, CERT-C:2016 MEM34-C, CERT-C:2016 FIO38-C, CERT-C:2016 ENV30-C, CERT-C:2016 ENV31-C, CERT-C:2016 ENV34-C, CERT-C:2016 SIG30-C, CERT-C:2016 SIG31-C, CERT-C:2016 SIG34-C, CERT-C:2016 SIG35-C, CERT-C:2016 ERR30-C, CERT-C:2016 ERR32-C, CERT-C:2016 CON30-C, CERT-C:2016 CON37-C, MISRA-C:2025 D1.2, MISRA-C:2025 D4.2, MISRA-C:2025 D4.3, MISRA-C:2025 R5.1, MISRA-C:2025 R5.8, MISRA-C:2025 R8.3, MISRA-C:2025 R8.4, MISRA-C:2025 R8.6, MISRA-C:2025 R8.11, MISRA-C:2025 R8.14, MISRA-C:2025 R11.1, MISRA-C:2025 R11.2, MISRA-C:2025 R11.5, MISRA-C:2025 R11.8, MISRA-C:2025 R17.9, MISRA-C:2025 R19.3, MISRA-C:2025 R21.5, MISRA-C:2025 R21.12, MISRA-C:2025 R21.13, MISRA-C:2025 R21.17, MISRA-C:2025 R21.19, MISRA-C:2025 R21.26, MISRA-C:2025 R22.2, MISRA-C:2025 R22.5, MISRA-C:2025 R22.8, MISRA-C:2025 R22.9, MISRA-C:2025 R22.10, MISRA-C:2025 R22.20
SYS-04 | retained | Required | baseline | BARR-C:2018 5.4.b, BARR-C:2018 5.5.a, BARR-C:2018 6.5.a, CERT-C:2016 DCL38-C, CERT-C:2016 DCL40-C, CERT-C:2016 MEM33-C, MISRA-C:2025 D1.1, MISRA-C:2025 R8.3, MISRA-C:2025 R8.11, MISRA-C:2025 R8.15, MISRA-C:2025 R18.7
SYS-05 | retained | Required | baseline | CERT-C:2016 EXP37-C
SYS-06 | revised | Required | baseline | —
SYS-07 | new | Required | baseline | CERT-C:2016 STR32-C, MISRA-C:2025 R21.14, MISRA-C:2025 R21.17, MISRA-C:2025 R21.18
SYS-08 | new | Required | baseline | BARR-C:2018 6.5.d
DEP-01 | revised | Mandatory | baseline | BARR-C:2018 1.1.a, MISRA-C:2025 R1.4, MISRA-C:2025 R1.5
DEP-02 | retained | Required | baseline | BARR-C:2018 4.3.d
DEP-03 | retained | Required | baseline | —
DEP-04 | retained | Required | baseline | —
DEP-05 | retained | Mandatory | baseline | —
DEP-06 | revised | Required | baseline | BARR-C:2018 1.1.b, BARR-C:2018 2.1.c, BARR-C:2018 6.5.d, CERT-C:2016 MSC40-C, MISRA-C:2025 D1.1, MISRA-C:2025 D2.1, MISRA-C:2025 R1.1, MISRA-C:2025 R1.4, MISRA-C:2025 R8.6, MISRA-C:2025 R20.8, MISRA-C:2025 R20.9
DEP-07 | new | Mandatory | baseline | —
DEP-08 | new | Required | distribution | —
DEP-09 | new | Required | distribution | —
DEP-10 | new | Required | service | —
TST-01 | revised | Mandatory | baseline | CERT-C:2016 FIO47-C, CERT-C:2016 MSC40-C, MISRA-C:2025 D2.1, MISRA-C:2025 R1.1, MISRA-C:2025 R2.3, MISRA-C:2025 R2.8
TST-02 | retained | Required | baseline | MISRA-C:2025 D3.1, MISRA-C:2025 D4.1
TST-03 | revised | Required | baseline | —
TST-04 | revised | Required | baseline | MISRA-C:2025 D5.1
TST-05 | retained | Advisory | baseline | BARR-C:2018 3.3.b, BARR-C:2018 4.3.a, BARR-C:2018 6.2.a, BARR-C:2018 8.2.b, MISRA-C:2025 R18.5
TST-06 | retained | Required | baseline | —
GOV-01 | retained | Mandatory | baseline | —
GOV-02 | retained | Mandatory | baseline | —
GOV-03 | retained | Required | baseline | —
GOV-04 | revised | Mandatory | baseline | —
GOV-05 | revised | Required | baseline | —
GOV-06 | retained | Advisory | baseline | —
GOV-07 | new | Required | open-source | —
GOV-08 | new | Required | open-source | —
GOV-09 | new | Required | baseline | MISRA-C:2025 D3.1
MEM-01 | new | Mandatory | baseline | CERT-C:2016 ARR32-C, CERT-C:2016 MEM33-C, CERT-C:2016 MEM35-C, MISRA-C:2025 D4.12, MISRA-C:2025 R18.7, MISRA-C:2025 R18.8
MEM-02 | new | Required | baseline | CERT-C:2016 DCL30-C, CERT-C:2016 EXP35-C, CERT-C:2016 MEM30-C, CERT-C:2016 ENV31-C, CERT-C:2016 CON34-C, MISRA-C:2025 R8.13, MISRA-C:2025 R8.14, MISRA-C:2025 R11.8, MISRA-C:2025 R17.8, MISRA-C:2025 R18.6, MISRA-C:2025 R19.1, MISRA-C:2025 R21.19, MISRA-C:2025 R21.20, MISRA-C:2025 R22.13
MEM-03 | new | Required | baseline | CERT-C:2016 MEM31-C
MEM-04 | new | Advisory | baseline | MISRA-C:2025 D4.12
MEM-05 | new | Advisory | baseline | MISRA-C:2025 R18.5
MEM-06 | new | Advisory | baseline | —
MEM-07 | new | Required | baseline | CERT-C:2016 EXP33-C, CERT-C:2016 MEM30-C, CERT-C:2016 FIO40-C, MISRA-C:2025 R9.1
MEM-08 | new | Required | baseline | MISRA-C:2025 D4.12
MEM-09 | new | Required | memory-sensitive | MISRA-C:2025 D4.12
MEM-10 | new | Required | memory-sensitive | MISRA-C:2025 D4.12
MEM-11 | new | Mandatory | external-memory | CERT-C:2016 MEM36-C, MISRA-C:2025 R21.3
MEM-12 | new | Mandatory | external-memory | CERT-C:2016 MEM30-C, CERT-C:2016 MEM31-C, CERT-C:2016 MEM34-C, CERT-C:2016 CON30-C, MISRA-C:2025 D4.13, MISRA-C:2025 R21.3, MISRA-C:2025 R22.1, MISRA-C:2025 R22.2, MISRA-C:2025 R22.15
MEM-13 | new | Required | external-memory | MISRA-C:2025 R21.3
MEM-14 | new | Required | baseline | —

## BARR-C:2018

[Barr Group’s Embedded C Coding Standard, 2018 edition](https://barrgroup.com/sites/default/files/barr_c_coding_standard_2018.pdf). Lettered provisions in chapters 1–8. Each letter includes its subordinate points.

Provision | Disposition | GDCS | Application rationale
--- | --- | --- | ---
1.1.a | adapted | DEP-01 | Pin the Go language baseline independently of the installed toolchain.
1.1.b | boundary-specific | SYS-03, DEP-06 | Mixed-language builds need explicit foreign compiler settings in the target record.
1.1.c | adapted | DOC-04, SYS-03 | Review compiler-specific directives and foreign overrides as build inputs.
1.1.d | inapplicable | — | Go cannot redefine language tokens with a preprocessor.
1.2.a | adapted | SRC-06 | Treat 80 columns as a reading goal so long test data can stay intact.
1.3.a | adapted | FMT-02, FMT-03 | Go grammar requires blocks for ordinary branches and loops.
1.3.b | adapted | FMT-02, FMT-03 | Putting the opening brace below the header can insert a semicolon in Go.
1.4.a | direct | FMT-05 | Keep parentheses where precedence could mislead a reader.
1.4.b | adapted | FMT-05 | Group complex conditions for clarity. Simple conjunctions can remain flat.
1.5.a | adapted | NAM-01, NAM-02 | Keep recognizable initialisms and spell out domain roles in wider scopes.
1.5.b | adapted | DOC-07 | Explain unfamiliar project abbreviations where a Go reader encounters the term. This remains advisory.
1.6.a | adapted | NUM-02, DOC-03 | Prove the range before conversion and explain a non-obvious proof at its use.
1.7.a | inapplicable | — | Go has no auto storage-class keyword.
1.7.b | inapplicable | — | Register selection belongs to the Go compiler.
1.7.c | direct | CTL-02 | Prefer structured branches and explicit returns to goto.
1.7.d | adapted | CTL-01 | An early continue can remove nesting when skip conditions are obvious.
1.8.a | adapted | API-04, NAM-01 | Keep state near its owner and use Go export visibility.
1.8.b | adapted | NAM-06, DAT-03 | Use typed constants for values and explicit ownership for writable data.
1.8.c | adapted | CON-01, CON-05, SYS-03 | Use synchronization for shared state. Device registers need separate target-specific review.
2.1.a | adapted | DOC-01, DOC-04 | Use Go documentation conventions and preserve special directive syntax.
2.1.b | adapted | SEC-06, DOC-04 | Review deceptive comments and compiler directives. URLs inside comments are ordinary Go text.
2.1.c | adapted | DOC-03, DOC-04, DEP-06 | Remove dead branches and test intentional build constraints, including diagnostic builds.
2.2.a | direct | DOC-01 | Write complete sentences for public contracts.
2.2.b | direct | DOC-03 | Explain an algorithm beside the code whose invariant it protects.
2.2.c | direct | DOC-03 | Describe the reason behind an operation and avoid repeating its syntax.
2.2.d | adapted | DOC-03 | Give subtle invariants more explanation than routine steps.
2.2.e | adapted | DOC-03 | Reference the source of an unusual algorithm where it affects maintenance.
2.2.f | adapted | DOC-08 | A maintained table or executable model can expose missing failure transitions as effectively as a diagram.
2.2.g | direct | DOC-02, DOC-03 | Document assumptions about callers and non-obvious implementation invariants.
2.2.h | adapted | DOC-01, DOC-05 | Document packages and exported contracts. Test examples that illustrate usage.
2.2.i | adapted | DOC-03 | Track temporary work by owner and issue without imposing a vocabulary of markers.
3.1.a | adapted | FMT-04 | Let gofmt separate control keywords from conditions.
3.1.b | adapted | FMT-04 | Use canonical spacing to make assignments easy to scan.
3.1.c | adapted | FMT-04 | Preserve gofmt decisions about tight arithmetic subexpressions.
3.1.d | adapted | FMT-04 | The formatter keeps prefix operators next to their operands.
3.1.e | adapted | FMT-04 | Keep Go pointer types and address operations in their canonical syntax.
3.1.f | inapplicable | — | Go has no ternary conditional operator.
3.1.g | adapted | FMT-04 | Go uses the same selector punctuation for a struct and its pointer.
3.1.h | adapted | FMT-04 | Preserve formatter spacing inside index and slice expressions.
3.1.i | adapted | FMT-04 | Use canonical spacing around grouped expressions.
3.1.j | adapted | FMT-04 | Keep calls visually distinct from control statements through normal Go layout.
3.1.k | adapted | FMT-04, FMT-06 | Let gofmt delimit parameters and retain trailing commas on wrapped lists.
3.1.l | adapted | FMT-04, FMT-05 | Use formatter spacing between the clauses of a three-part for loop.
3.1.m | adapted | FMT-05 | Avoid explicit terminators outside headers and other syntactically necessary contexts.
3.2.a | adapted | SRC-03, FMT-01 | Let gofmt align grouped declarations without manual space padding.
3.2.b | adapted | SRC-03, FMT-01 | Keep formatter alignment of struct fields stable across editors.
3.2.c | adapted | FMT-01, FMT-04 | Use gofmt even when adjacent assignments have different widths.
3.2.d | inapplicable | — | Go has no column-sensitive preprocessor marker.
3.3.a | direct | FMT-05 | Keep ordinary statements on separate lines to expose control flow.
3.3.b | adapted | FMT-05, TST-05 | Separate responsibilities visibly and split complex blocks when needed.
3.3.c | adapted | SRC-02 | A terminating LF is machine-checkable without a sentinel comment.
3.4.a | adapted | SRC-03, SRC-04 | Use Go tabs with shared eight-column stops for predictable review.
3.4.b | direct | FMT-04 | Align switch clauses and indent their bodies consistently.
3.4.c | adapted | FMT-06, SRC-06 | Wrap at logical boundaries and group related arguments.
3.5.a | adapted | SRC-03, SRC-04 | Keep hard tabs emitted by gofmt and standardize editor rendering.
3.6.a | direct | SRC-02 | Require LF on disk to avoid platform-dependent changes.
3.6.b | adapted | SRC-01, SRC-05, SEC-06 | Reject hazardous source controls while preserving intentional raw literal data.
4.1.a | adapted | IMP-01, IMP-02 | Use separate Go conventions for file and package names.
4.1.b | adapted | IMP-01 | Distinguish files by meaningful names and preserve target suffixes.
4.1.c | inapplicable | — | Go has no public header file namespace.
4.1.d | adapted | IMP-02 | Go identifies a command by package main. Its source file may use another name.
4.2.a | inapplicable | — | Go declarations carry implementations without paired headers.
4.2.b | inapplicable | — | Package imports require no header guards.
4.2.c | adapted | API-01, API-04 | Keep the callable surface narrow and hide mutable storage behind an owner.
4.2.d | adapted | API-01 | Keep private implementation dependencies out of consumer interfaces.
4.3.a | direct | TST-05 | Split code when responsibility changes.
4.3.b | adapted | NAM-06, API-03 | Group related Go declarations for navigation and protect initializer dependencies. Layout is advisory.
4.3.c | inapplicable | — | Go checks declarations and definitions together without a matching include.
4.3.d | adapted | IMP-03, DEP-02 | Review import provenance and reject unintended local module replacements.
4.3.e | adapted | IMP-03, IMP-04 | The compiler rejects unused ordinary imports. Explain imports kept for their effects.
4.3.f | inapplicable | — | Go imports packages and cannot textually include another Go file.
4.4.a | adapted | IMP-06 | Version and test scaffolds where used. A handwritten Go file needs no mandatory boilerplate.
5.1.a | adapted | NAM-01 | Go type names use capitalization to encode visibility.
5.1.b | adapted | NAM-06, NUM-01 | Use named types for distinct domain quantities and units.
5.1.c | adapted | IMP-02 | The package selector supplies the namespace for exported types.
5.2.a | direct | NUM-01 | Specify widths and byte order for external representations.
5.2.b | adapted | NUM-01 | Go offers fixed-width types for exact formats and int for ordinary indexing.
5.2.c | adapted | DAT-01 | Separate bytes from Unicode code points in text processing.
5.3.a | adapted | INP-04, NUM-04 | Decode bit fields explicitly and validate shifts.
5.3.b | adapted | NUM-01, NUM-04 | Choose a deliberate width and signedness for bit operations.
5.3.c | adapted | NUM-02 | Typed operands require explicit conversion. Validate the range first.
5.4.a | adapted | NUM-05 | Keep exact quantities integral and document tolerance where approximation is acceptable.
5.4.b | adapted | NUM-05, SYS-04 | Define precision, target assumptions, comparison tolerance and non-finite handling.
5.5.a | direct | INP-04, SYS-04 | Encode fields explicitly and verify offsets at ABI boundaries.
5.5.b | direct | INP-04 | Use explicit masks and wire order independent of compiler layout.
5.6.a | inapplicable | — | Go has a built-in Boolean type with no implicit integer truth values.
5.6.b | inapplicable | — | Conditions require Boolean values by construction.
6.1.a | inapplicable | — | The Go parser rejects keywords as function names.
6.1.b | adapted | NAM-03 | Preserve the meaning of built-ins and package references at call sites.
6.1.c | adapted | NAM-01 | Express function visibility with the initial letter.
6.1.d | adapted | NAM-02, SRC-06 | Prefer useful names over a fixed identifier length limit.
6.1.e | adapted | NAM-01 | Exported functions begin with an uppercase letter in Go.
6.1.f | inapplicable | — | Go provides no preprocessor macros to name.
6.1.g | adapted | NAM-01 | Mark function word boundaries with MixedCaps.
6.1.h | adapted | DOC-01, IMP-02 | Choose a clear operation as read alongside its package qualifier and documentation.
6.1.i | adapted | IMP-02 | Avoid repeating the package name in exported function names.
6.2.a | adapted | TST-05 | Use responsibility and nesting to judge whether to split a function.
6.2.b | inapplicable | — | Source layout is independent of physical pagination.
6.2.c | adapted | CTL-01, RES-01 | Return early on errors and verify cleanup on every path.
6.2.d | adapted | DOC-01 | Go exposes typed declarations directly. Document the exported contract there.
6.2.e | adapted | NAM-01 | Use unexported names for package-private operations.
6.2.f | adapted | NAM-02, DOC-02 | Name parameter roles and clarify units or accepted ranges for callers.
6.3.a | inapplicable | — | Ordinary Go functions provide typed reusable operations without textual substitution.
6.3.b | inapplicable | — | Macro expansion, repeated parameter evaluation and control transfer through macros are foreign to Go.
6.4.a | adapted | CON-03, CTX-06 | Track worker lifetime and shutdown explicitly even for anonymous goroutines.
6.5.a | boundary-specific | SYS-03, SYS-04 | Interrupt entry and calling conventions belong to target-specific adapters.
6.5.b | inapplicable | — | Native Go has no portable interrupt handler naming convention.
6.5.c | boundary-specific | SYS-03 | Encapsulate any foreign interrupt entry point behind its target contract.
6.5.d | boundary-specific | SYS-08, SYS-03, DEP-06 | Review the final linked startup image only on targets where the project controls event routing.
7.1.a | inapplicable | — | Language keywords cannot be variable identifiers.
7.1.b | adapted | NAM-03 | Avoid shadowing built-ins and live imports.
7.1.c | adapted | NAM-01 | Use conventional capitalization for variable scope.
7.1.d | adapted | NAM-02 | A meaningful persistent name can justify its length.
7.1.e | adapted | NAM-02 | Short loop indexes are idiomatic when their scope is small.
7.1.f | adapted | NAM-01 | Variable capitalization conveys exported status and word breaks.
7.1.g | adapted | NAM-02, NAM-06 | Name the quantity and unit independently of a changeable numeric value.
7.1.h | adapted | NAM-01 | Use mixedCaps for multiword local variables.
7.1.i | direct | NAM-02 | Name persistent state by its role.
7.1.j | adapted | API-04 | Encapsulate writable globals so ownership is clear without a naming prefix.
7.1.k | adapted | NAM-02 | The variable name describes the role and the type records pointer semantics.
7.1.l | adapted | NAM-02 | Describe the role of a destination even when it holds another pointer.
7.1.m | adapted | NAM-02 | A Boolean name can describe its predicate without encoding an integer representation.
7.1.n | adapted | NAM-02 | Give handles a resource-specific name.
7.1.o | inapplicable | — | GDCS does not compose type prefixes in variable names.
7.2.a | adapted | API-02, DAT-04 | Validate zero-value usability. Initialize maps before writing.
7.2.b | direct | NAM-06 | Declare a local near its first meaningful use.
7.2.c | adapted | API-03, API-04, NAM-06 | Group related state under an explicit owner with deterministic initialization.
7.2.d | inapplicable | — | An uninitialized pointer variable receives the nil zero value automatically.
8.1.a | inapplicable | — | Multiple Go declarations have no comma operator with side effects.
8.2.a | adapted | CTL-01 | Prefer a short guard when it clarifies the successful path.
8.2.b | adapted | CTL-01, TST-05 | Review deep nesting and split responsibilities without imposing a fixed depth.
8.2.c | inapplicable | — | A Go assignment can initialize an if statement but cannot serve as its condition.
8.2.d | adapted | CTL-01, CTL-03 | Make unknown states explicit when dispatching. Return guards need no empty else.
8.3.a | adapted | FMT-04 | Go switch cases terminate implicitly. Indent case bodies with gofmt.
8.3.b | adapted | CTL-03 | Provide a safe fallback for state dispatch, scoped to enumerations.
8.3.c | adapted | CTL-02 | Combine equivalent cases and avoid explicit fallthrough.
8.4.a | direct | NAM-06 | Name domain bounds and keep obvious arithmetic identities local.
8.4.b | inapplicable | — | Loop conditions must be Boolean expressions. An assignment belongs in another clause.
8.4.c | adapted | CTL-04 | Use an interruptible Go service loop with a documented termination path.
8.4.d | adapted | CTL-01, CON-06 | Remove accidental empty loops and check intentional waits for busy spinning.
8.5.a | direct | CTL-02 | Limit jumps and make the intended destination clear.
8.5.b | adapted | CTL-05, CTL-06 | Handle failure by returning errors, preserving cleanup before process exit.
8.6.a | inapplicable | — | Assignment is a statement, so accidental assignment in an equality test fails to parse.

## CERT-C:2016

[SEI CERT C Coding Standard, 2016 edition](https://www.sei.cmu.edu/forms/secure-coding-form/). Numbered C rules in the 2016 edition. The evolving wiki and separate recommendations are outside this audit.

Provision | Disposition | GDCS | Application rationale
--- | --- | --- | ---
PRE30-C | inapplicable | — | Go has no token-pasting stage capable of manufacturing character escapes.
PRE31-C | inapplicable | — | A Go function receives evaluated arguments without textual parameter substitution.
PRE32-C | inapplicable | — | Go compiler directives cannot be embedded inside a macro invocation.
DCL30-C | adapted | DAT-03, MEM-02, SYS-02 | Tie borrowed storage to its owner. Check liveness separately across foreign calls.
DCL31-C | inapplicable | — | The compiler resolves declarations and allows package definitions to follow their uses.
DCL36-C | boundary-specific | SYS-03 | Review exported symbols and linkage on the foreign side of the adapter.
DCL37-C | adapted | NAM-03 | Go allows shadowed built-ins. Preserve their names where accidental rebinding is hazardous.
DCL38-C | boundary-specific | SYS-03, SYS-04 | Check flexible tail layouts with the foreign compiler on every supported target.
DCL39-C | direct | INP-04, SEC-11 | Encode approved fields individually to keep padding and private state off the wire.
DCL40-C | boundary-specific | SYS-03, SYS-04 | Compare the signatures and layouts expected by both sides of a foreign call.
DCL41-C | inapplicable | — | A Go switch permits a scoped initializer and requires clauses in the body.
EXP30-C | adapted | CTL-07 | Make the sequence explicit when a permitted ordering changes the observed Go value or state.
EXP32-C | boundary-specific | SYS-03 | Volatile device access depends on the target adapter. Ordinary Go synchronization serves a different purpose.
EXP33-C | adapted | API-02, MEM-07 | Check zero-value invariants and reinitialize reused objects before a new borrower sees them.
EXP34-C | adapted | DOC-02, RES-01 | State nil contracts and check acquisition results before dereferencing a resource.
EXP35-C | adapted | DAT-03, MEM-02 | Copy temporary views before mutation outside their permitted lifetime.
EXP36-C | direct | SYS-02 | Prove alignment when converting a pointer to a different target type.
EXP37-C | adapted | SYS-03, SYS-05 | The compiler checks ordinary calls. Check dynamic and foreign signatures explicitly.
EXP39-C | direct | SYS-01, SYS-02 | Isolate unsafe conversions and verify supported pointer representations.
EXP40-C | inapplicable | — | Go constants are immutable and have no addressable backing object.
EXP42-C | adapted | INP-04 | Compare meaningful fields and avoid interpreting padding as data.
EXP43-C | boundary-specific | SYS-03, DAT-03 | Account for foreign aliasing promises when passing overlapping slices.
EXP44-C | adapted | CTL-08 | Check the evaluation contract of Go size and range operands before relying on an effect.
EXP45-C | inapplicable | — | An assignment cannot directly produce a Boolean condition in Go.
EXP46-C | inapplicable | — | Go rejects bitwise operations on Boolean operands.
INT30-C | direct | NUM-03 | Check unsigned arithmetic before use and document deliberately modular operations.
INT31-C | direct | NUM-02 | Validate both bounds before converting an integer.
INT32-C | direct | NUM-03 | Verify signed intermediate values even though Go defines overflow behavior.
INT33-C | direct | NUM-04 | Reject zero divisors and handle the exceptional signed quotient.
INT34-C | adapted | NUM-04 | Reject negative or out-of-field shifts even where Go defines oversized shifts.
INT35-C | direct | NUM-01 | Choose widths from the data contract and account for machine-sized int.
INT36-C | direct | SYS-02 | Preserve pointer validity across permitted address conversions. A uintptr cannot retain a Go object.
FLP30-C | adapted | CTL-04, NUM-05 | Prove a loop makes progress despite rounding or count iterations with an integer.
FLP32-C | direct | NUM-05 | Define the permitted domain and detect non-finite results.
FLP34-C | direct | NUM-05 | Check floating values against destination bounds.
FLP36-C | direct | NUM-05 | Preserve exact integral protocol values through decoding and conversion.
FLP37-C | adapted | NUM-05, DAT-07 | Choose equality or tolerance by domain, including treatment of NaN.
ARR30-C | direct | DAT-06, SYS-02 | Check slice indexes and prove bounds for approved unsafe access.
ARR32-C | adapted | INP-02, MEM-01 | Validate variable slice sizes and aggregate byte counts before allocating.
ARR36-C | boundary-specific | SYS-02 | Plain Go cannot order pointers. Review unsafe address arithmetic within the same allocation.
ARR37-C | boundary-specific | SYS-02 | Keep unsafe pointer offsets within the original object.
ARR38-C | boundary-specific | SYS-02, SYS-03 | Check the buffer extent passed to foreign library functions.
ARR39-C | boundary-specific | NUM-03, SYS-02 | Distinguish byte offsets from element counts when computing an unsafe address.
STR30-C | inapplicable | — | An ordinary Go string cannot be mutated through indexing.
STR31-C | adapted | INP-02, DAT-01 | Budget encoded bytes separately from code points.
STR32-C | boundary-specific | SYS-03, SYS-07 | Validate terminators and embedded zero bytes at C string boundaries.
STR34-C | adapted | DAT-01, NUM-02 | Use byte for raw data and check signed conversions explicitly.
STR37-C | boundary-specific | SYS-03, NUM-02 | Check the domain of the foreign character API before converting byte values.
STR38-C | adapted | DAT-01 | Distinguish byte sequences from code points when choosing text operations.
MEM30-C | direct | MEM-02, MEM-07, MEM-12 | End access before releasing external storage or returning a buffer to another borrower.
MEM31-C | adapted | MEM-03, MEM-12 | Drop unintended Go references and release external storage deterministically.
MEM33-C | boundary-specific | SYS-04, MEM-01 | Check the header and trailing storage sizes when copying a foreign variable-sized object.
MEM34-C | boundary-specific | SYS-03, MEM-12 | Pair releases with the owning allocator. Go heap storage remains runtime-managed.
MEM35-C | direct | NUM-03, MEM-01 | Check the full allocation size, including multiplication and padding.
MEM36-C | boundary-specific | SYS-02, MEM-11 | Recheck alignment and invalidate old views after an external allocation moves.
FIO30-C | adapted | SEC-05 | Treat external text as event data and keep diagnostic structure under program control.
FIO32-C | adapted | RES-07, INP-05 | Constrain acquisition and confirm the opened object's capabilities before regular-file operations.
FIO34-C | direct | RES-04 | Process returned bytes independently of an accompanying end-of-stream error.
FIO37-C | adapted | RES-04, INP-06 | Handle zero-length input and empty records explicitly.
FIO38-C | boundary-specific | SYS-03 | Keep foreign stream state opaque and respect its ownership contract.
FIO39-C | adapted | RES-03 | Flush pending output and define buffering behavior when changing I/O direction.
FIO40-C | adapted | RES-04, MEM-07 | Use only the returned bytes and reset stale data before reuse.
FIO41-C | inapplicable | — | Go stream calls do not expand their arguments as C macros.
FIO42-C | direct | RES-01, RES-02 | Close acquired files on every path and control lifetime inside loops.
FIO44-C | inapplicable | — | Go uses explicit seek offsets and origins without C stream position tokens.
FIO45-C | direct | INP-05 | Confine path resolution at operation time and test substitution races.
FIO46-C | adapted | RES-01 | Give each file a clear owner and end use before close.
FIO47-C | adapted | TST-01 | Use applicable static checks for format and argument mismatches. Dynamic formats need review.
ENV30-C | boundary-specific | SYS-03 | Keep pointers borrowed from foreign environment APIs read-only where required.
ENV31-C | boundary-specific | SYS-03, MEM-02 | End use of a borrowed foreign environment view before it can be invalidated.
ENV32-C | adapted | CTL-06, CTX-06 | Complete shutdown before exit because os.Exit bypasses deferred calls.
ENV33-C | direct | SEC-04 | Pass validated arguments to a fixed executable and avoid shell interpolation.
ENV34-C | boundary-specific | DAT-03, SYS-03 | Copy transient foreign data before another call can replace it.
SIG30-C | boundary-specific | SYS-03 | Review async signal safety separately for native handlers reached through cgo.
SIG31-C | boundary-specific | SYS-03, CON-01 | Audit state accessed by interruptible foreign callbacks.
SIG34-C | boundary-specific | SYS-03 | Keep foreign signal registration under explicit adapter ownership.
SIG35-C | boundary-specific | SYS-03 | Review native fault handling against the platform and Go runtime contracts.
ERR30-C | boundary-specific | SYS-03 | Define when the wrapper may inspect a foreign error indicator.
ERR32-C | boundary-specific | SYS-03 | Determine foreign call failure from its contract before interpreting errno.
ERR33-C | direct | ERR-01, ERR-03 | Check returned errors and preserve the failure when propagating it.
CON30-C | boundary-specific | SYS-03, MEM-12 | Release per-thread native resources on the correct thread.
CON31-C | adapted | CON-02, CTX-06 | Quiesce workers before dismantling shared synchronization state.
CON32-C | adapted | CON-01, CON-05 | Synchronize updates to a shared word even when workers edit different bits.
CON33-C | direct | DOC-02, CON-01 | Respect library concurrency contracts when sharing mutable handles.
CON34-C | adapted | MEM-02, CTX-06 | Join workers before reclaiming storage they may still borrow.
CON35-C | direct | CON-02 | Define a consistent lock acquisition order.
CON36-C | adapted | CON-06, CON-07 | Recheck the predicate after waking because another goroutine may have changed it.
CON37-C | boundary-specific | SYS-03 | Review foreign signal setup alongside runtime and thread ownership.
CON38-C | adapted | CON-02, CON-06, CON-07 | Check predicate protection and progress under contention.
CON39-C | adapted | CON-03, CTX-06 | Balance task accounting. Multiple goroutines may wait for the same group.
CON40-C | adapted | CON-05 | Take a coherent snapshot when an invariant depends on one observed atomic value.
CON41-C | adapted | RES-06, CON-06 | Bound retries and distinguish transient failure from loss of progress.
MSC30-C | direct | SEC-03 | Use a cryptographic source for unpredictable values.
MSC32-C | adapted | SEC-03 | Leave entropy acquisition for sensitive operations to crypto/rand.
MSC33-C | adapted | INP-01, NUM-06 | Validate external time fields and check scaling before using a duration.
MSC37-C | adapted | CTL-01 | The compiler checks termination of result-bearing functions. Prefer explicit result values.
MSC38-C | inapplicable | — | Go predefined identifiers do not expand into preprocessor macros.
MSC39-C | inapplicable | — | Go variadic parameters are typed slices without a mutable va_list cursor.
MSC40-C | adapted | TST-01, DEP-06 | Require a successful build for every shipped target and investigate diagnostics.

## MISRA-C:2025

[MISRA C:2025 · publisher edition](https://misra.org.uk/product/misra-c2025/). Private inventory and Go mapping review. Includes one inactive identifier for continuity. The relationships express engineering analogies.

Provision | Disposition | GDCS | Application rationale
--- | --- | --- | ---
D1.1 | adapted | SYS-04, DEP-06 | Record and test the supported target assumptions that can change results.
D1.2 | adapted | DOC-04, SYS-03 | Review compiler directives and isolate nonportable build dependencies.
D2.1 | direct | TST-01, DEP-06 | Build every supported configuration, including files selected only by target tags.
D3.1 | adapted | GOV-09, TST-02 | Account for shipped behavior in both directions. Trace critical decisions individually and routine behavior by coherent groups.
D4.1 | adapted | INP-06, CTL-05, TST-02 | Test failure behavior and control the boundaries where a panic can escape.
D4.2 | boundary-specific | SYS-03 | Assembly is a native interface in GDCS. Document its ABI and lifecycle in the boundary review.
D4.3 | adapted | SYS-03 | Keep architecture-specific routines behind a reviewed Go interface.
D4.4 | adapted | DOC-03 | The advisory comment policy covers obsolete commentary and dead code. It sets no blanket restriction on executable examples in comments.
D4.5 | direct | SEC-06 | Review identifiers and comments for visual deception.
D4.6 | adapted | NUM-01 | Use fixed widths where representation matters and retain int for ordinary indexes.
D4.7 | direct | ERR-01 | Inspect returned failures, including those from deferred operations.
D4.8 | adapted | API-01, API-04 | A small consumer interface limits operations. Encapsulation of writable representation is a separate owner responsibility.
D4.9 | inapplicable | — | Go calls do not compete with preprocessor function macros.
D4.10 | inapplicable | — | Package identity handles imports without header guard conventions.
D4.11 | adapted | DOC-02, INP-01 | Check input against the called API's documented preconditions.
D4.12 | adapted | MEM-01, MEM-04, MEM-08, MEM-09, MEM-10 | Bound admitted bytes and retained work for every applicable project. Allocation reduction is advisory. Budget and measurement gates apply to the memory-sensitive profile.
D4.13 | direct | RES-01, RES-02, RES-03, RES-05, MEM-12 | Check acquisition, deferred cleanup scope and finalization in sequence. MEM-12 adds explicit release when external memory is present.
D4.14 | direct | INP-01 | Check values at trust boundaries before using them.
D4.15 | adapted | NUM-05 | The domain decides whether exceptional floating values are permissible. NUM-05 explicitly addresses finite-only boundaries.
D5.1 | direct | CON-01, TST-04 | Synchronize conflicting accesses and exercise representative workloads with race detection.
D5.2 | adapted | CON-02, CON-06, CTX-05 | Lock ordering, progress tests and shutdown analysis address potential deadlock paths. No single test proves all schedules safe.
D5.3 | adapted | CON-03, CON-06, CTX-06 | Bound and account for goroutines, then join workers on shutdown. Scheduling runtime threads remains a different concern.
R1.1 | adapted | TST-01, DEP-06 | Require successful compilation on each target with the chosen toolchain.
R1.3 | adapted | SYS-02, CON-01, CTL-07 | Review pointer validity, unsynchronized access and evaluation order. These cover selected Go hazards only.
R1.4 | adapted | DEP-01, DEP-06 | Control compiler features by the approved toolchain and language baseline.
R1.5 | adapted | DOC-06, DEP-01 | Document migration away from obsolete APIs and review toolchain changes.
R2.1 | direct | CTL-01 | Remove branches that execution cannot reach.
R2.2 | direct | CTL-01, DOC-03 | Eliminate meaningless assignments and dead implementation fragments.
R2.3 | adapted | CTL-01, TST-01 | Use the pinned unused check through the static baseline for eligible private declarations. Exported API reachability still needs review.
R2.4 | inapplicable | — | Go has no independent namespace for C type tags.
R2.5 | inapplicable | — | Go packages contain no macro declarations.
R2.6 | inapplicable | — | The compiler rejects unused Go labels.
R2.7 | adapted | API-07 | Distinguish redundant Go inputs from stable callback signatures and review ignored obligations.
R2.8 | adapted | CTL-01, TST-01 | Use the pinned unused diagnostic for private declarations and review package state that tooling considers externally reachable.
R3.1 | adapted | SEC-06 | Check deceptive delimiters in context. Documentation may contain URLs or literal Go syntax.
R3.2 | inapplicable | — | A trailing backslash does not splice lines in a Go comment.
R4.1 | inapplicable | — | Go lexical rules fix the number of digits in octal and hexadecimal byte escapes.
R4.2 | inapplicable | — | Go performs no trigraph replacement.
R5.1 | adapted | IMP-04, NAM-03, SYS-03 | Use explicit package qualifiers and resolve import collisions. Check linker symbol identity separately at a native boundary.
R5.2 | inapplicable | — | Go rejects conflicting ordinary declarations in the same block.
R5.3 | direct | NAM-03 | Check shadowing across nested scopes, especially short declarations.
R5.4 | inapplicable | — | There is no Go macro namespace.
R5.5 | inapplicable | — | Ordinary Go identifiers cannot collide with preprocessor macros.
R5.6 | adapted | NAM-03 | Keep named types visible by avoiding confusing local shadowing.
R5.7 | inapplicable | — | A Go named type needs no distinct struct tag identifier.
R5.8 | boundary-specific | SYS-03 | Verify foreign symbol names at the linker and ABI boundary.
R5.9 | inapplicable | — | Go package scopes replace file-local C linkage.
R5.10 | adapted | NAM-03 | Protect built-ins even where the Go compiler allows a local declaration.
R6.1 | adapted | INP-04 | Choose explicit wire formats for packed fields instead of a compiler bit-field layout.
R6.2 | adapted | NUM-01, INP-04 | Specify how a one-bit flag maps to a Boolean value.
R6.3 | inapplicable | — | Go has neither C unions nor declared bit-fields.
R7.1 | adapted | NUM-07 | Use explicit base markers to keep intended Go octal values legible, including permission masks.
R7.2 | adapted | NAM-06, NUM-01 | Use typed constants where the domain requires unsigned representation.
R7.3 | inapplicable | — | Go integer literals have no long suffix that resembles a digit.
R7.4 | inapplicable | — | String literals produce immutable string values.
R7.5 | inapplicable | — | Integer constants require no C implementation macros in Go.
R7.6 | inapplicable | — | Go has no width-selecting standard integer macros.
R8.1 | adapted | NAM-02, NAM-06, NUM-01 | Give units and domain constants explicit meaning and choose fixed widths at wire boundaries. Ordinary Go inference remains available.
R8.2 | adapted | NAM-02, DOC-02, API-07 | Document parameter roles and preserve intentional unused inputs in constrained Go signatures.
R8.3 | boundary-specific | SYS-03, SYS-04 | Go methods do not require separate prototypes. Check foreign declarations and ABI layouts where the compiler cannot compare the two sides. Receiver naming is unrelated.
R8.4 | boundary-specific | SYS-03 | Verify ABI declarations against the foreign implementation when ordinary Go checking ends.
R8.5 | inapplicable | — | Public Go definitions are imported from a package without separate extern declarations.
R8.6 | boundary-specific | SYS-03, DEP-06 | Check externally linked symbols in every relevant native build.
R8.7 | adapted | API-01, API-04 | Limit exported dependencies and keep state private to its owner.
R8.8 | inapplicable | — | Go uses package scope without a static linkage specifier.
R8.9 | adapted | NAM-06, API-04 | Prefer short declaration lifetimes and an explicit owner for writable state. A total restriction on package-level declarations would exceed the cited policies.
R8.10 | inapplicable | — | Go compiler inlining does not change identifier linkage.
R8.11 | boundary-specific | SYS-03, SYS-04 | Verify fixed buffer lengths where native declarations cross an ABI.
R8.12 | adapted | CTL-03 | Address numeric aliases explicitly when dispatching on named states.
R8.13 | adapted | DAT-03, MEM-02 | Document who can mutate the referent because Go pointers lack const qualification.
R8.14 | boundary-specific | SYS-03, DAT-03, MEM-02 | Document native aliasing assumptions and the lifetime and mutation rights of each overlapping Go view.
R8.15 | boundary-specific | SYS-02, SYS-04 | Verify actual alignment on each side of a foreign interface.
R8.16 | inapplicable | — | Ordinary Go declarations have no numeric alignment specifier.
R8.17 | inapplicable | — | Go cannot attach multiple C alignment specifiers to a declaration.
R8.18 | inapplicable | — | Go has no header-level tentative definitions.
R8.19 | inapplicable | — | Go package imports require no extern declarations.
R9.1 | adapted | API-02, DAT-04, MEM-07 | Go initializes ordinary storage. Validate domain zero values, initialize maps before writes and reset reused objects before transfer.
R9.2 | inapplicable | — | Go composite literals use language-defined delimiters.
R9.3 | adapted | API-02 | Go fills omitted array elements with zero values. Check whether those values are valid.
R9.4 | inapplicable | — | Repeating an explicit struct field or constant array index in a Go literal fails compilation.
R9.5 | inapplicable | — | Go computes an inferred array length as part of its static type.
R9.6 | inapplicable | — | Go has no chained C designators inside an aggregate initializer.
R9.7 | adapted | API-02, CON-05 | Check the initial state required by an atomic invariant before publication.
R10.1 | adapted | NUM-01, NUM-02 | Check units and signedness when selecting operand types.
R10.2 | adapted | DAT-01 | Distinguish byte arithmetic from code point operations.
R10.3 | adapted | NUM-01, NUM-02 | Check units and destination range where conversion is explicit. Go does not use the C implicit conversion model.
R10.4 | adapted | NUM-02 | Go rejects most mixed typed arithmetic. Review explicit conversions and untyped constants.
R10.5 | adapted | NUM-02, NUM-05 | Check the target range before narrowing. A floating-point conversion can also require a finiteness check and an explicit precision policy.
R10.6 | adapted | NUM-03 | Prove the intermediate operation safe. Widening operands first is one option. A wider result variable cannot recover a wrapped intermediate.
R10.7 | adapted | NUM-03 | Check intermediate widths before combining typed operands.
R10.8 | adapted | NUM-02, NUM-03 | Review the original arithmetic and the subsequent conversion separately. GDCS does not prohibit every widening conversion.
R11.1 | boundary-specific | SYS-03 | Review native callback representations. Go function values are opaque.
R11.2 | boundary-specific | SYS-03 | Preserve the opaque contract of foreign handles.
R11.3 | boundary-specific | SYS-01, SYS-02 | Check adapter approval for direct unsafe imports separately from the bounds, representation and alignment of an individual conversion.
R11.4 | boundary-specific | SYS-01, SYS-02 | Review any direct unsafe import. An integer address supplies no Go liveness guarantee. Preserve pointer validity throughout the operation.
R11.5 | boundary-specific | SYS-01, SYS-02, SYS-03 | Confirm native buffer type, extent and ownership. A direct unsafe import adds an independent approval requirement.
R11.6 | boundary-specific | SYS-01, SYS-02 | Review adapter approval and the permitted conversion pattern. Do not use an integer round trip to retain a Go object.
R11.8 | boundary-specific | SYS-03, MEM-02, CON-05 | Carry foreign write permissions and borrow duration into the Go API. Apply atomic access rules only to actual shared atomic state.
R11.9 | inapplicable | — | Go has a dedicated nil value and no integer null pointer literal.
R11.10 | inapplicable | — | Go has no atomic qualifier for void.
R11.11 | inapplicable | — | A Go pointer cannot act as a Boolean expression.
R12.1 | direct | FMT-05 | Parenthesize mixed operations where the intended grouping could be unclear.
R12.2 | direct | NUM-04 | Check shift counts against the width of the intended field.
R12.3 | inapplicable | — | Go commas separate syntax elements without forming expression operators.
R12.4 | adapted | NUM-03 | Go checks constant representability. Validate arithmetic after a value becomes variable.
R12.5 | inapplicable | — | Go array parameters retain their length in the type without C pointer decay.
R12.6 | adapted | CON-05 | Use typed atomic operations and protect coupled fields with an appropriate invariant.
R13.1 | adapted | API-03, CTL-07 | Keep package initialization deterministic. Explicitly sequence dependent effects in local expressions.
R13.2 | adapted | CTL-07 | Review interacting reads and writes under all orders allowed by Go, even inside one goroutine.
R13.3 | inapplicable | — | Go increments and decrements are statements.
R13.4 | inapplicable | — | A Go assignment has no expression result.
R13.5 | adapted | CTL-08 | Keep mandatory work independent of short-circuit decisions while retaining intentional guards.
R13.6 | adapted | CTL-08 | Exercise effect counts in unevaluated Go operands and distinguish ordinary evaluated calls.
R14.1 | adapted | CTL-04, NUM-05 | Prove termination despite floating rounding, preferably with an integral count.
R14.2 | adapted | CTL-04 | Make loop progress and exit conditions reviewable across all Go loop forms.
R14.3 | adapted | CTL-01, CTL-04 | Remove unreachable conditions while keeping intentional service loops interruptible.
R14.4 | inapplicable | — | Go requires Boolean branch and loop conditions.
R15.1 | direct | CTL-02 | Avoid goto in ordinary control flow.
R15.2 | adapted | CTL-02 | Review each exceptional jump for a clear destination, including backward jumps.
R15.3 | adapted | CTL-02 | Go restricts jumps across scopes and the policy discourages goto.
R15.4 | adapted | CTL-02, CTL-04 | Keep loop exits clear. Several explicit exits can avoid an artificial flag.
R15.5 | inapplicable | — | Disapplied in the 2025 edition. Go guard returns are a separate design choice.
R15.6 | inapplicable | — | Go grammar already requires blocks for if and for bodies.
R15.7 | adapted | CTL-01 | Use early returns to keep the successful path flat without a redundant final else.
R16.1 | adapted | CTL-02, CTL-03 | Combine equivalent switch clauses and handle unknown states.
R16.2 | inapplicable | — | The Go grammar enforces placement of case clauses.
R16.3 | adapted | CTL-02 | Go terminates a switch clause implicitly. Avoid explicit fallthrough.
R16.4 | adapted | CTL-03 | Require safe defaults for named state dispatch.
R16.5 | adapted | CTL-09 | Use an advisory fallback position that preserves intended control flow in Go switches.
R16.6 | adapted | CTL-09 | Prefer a direct conditional for a trivial dispatch. Retain meaningful type bindings and grouped cases.
R16.7 | inapplicable | — | Go permits an expressionless switch as an idiomatic sequence of Boolean guards.
R17.1 | adapted | DAT-02 | Go variadic arguments form a typed slice. Check whether a caller intends expansion.
R17.2 | adapted | CTL-04 | Bound recursion when its depth can grow with untrusted input.
R17.3 | inapplicable | — | A call to an undeclared identifier fails a Go build.
R17.4 | adapted | CTL-01 | Result-bearing Go functions need terminating control flow. CTL-01 adds explicit values and addresses an important case that still compiles with named results.
R17.5 | adapted | DAT-06, INP-02 | Check available slice lengths before an operation that expects a fixed extent.
R17.7 | adapted | ERR-01, DAT-02 | Preserve error outcomes and returned append results. Other discards depend on contract.
R17.8 | adapted | DAT-03, MEM-02 | Document mutation through reference-bearing parameters. Rebinding a local copy is harmless to its caller.
R17.9 | boundary-specific | SYS-03 | Verify native control-transfer assumptions at a function boundary.
R17.10 | inapplicable | — | Go has no non-returning function type qualifier.
R17.11 | adapted | DOC-02, CTL-04, CTX-05 | Document blocking operations, their termination conditions and the shutdown mechanism. No function qualifier is implied.
R17.12 | inapplicable | — | Go treats functions as ordinary typed values and permits passing them to callers.
R17.13 | inapplicable | — | C qualifiers on function types have no Go counterpart.
R18.1 | boundary-specific | SYS-02 | Prove the bounds of the originating allocation for every unsafe offset.
R18.2 | boundary-specific | SYS-02 | Verify common allocation and lifetime before computing an address difference.
R18.3 | inapplicable | — | Typed Go pointers cannot be compared with relational operators.
R18.4 | adapted | SYS-01, SYS-02 | Require review for unsafe address manipulation and prefer safe indexing.
R18.5 | adapted | MEM-05, TST-05 | Judge indirection by measured scan cost and clarity. There is no fixed depth ceiling.
R18.6 | adapted | MEM-02, SYS-02 | Go escape handling preserves ordinary locals. Verify borrowed and foreign pointer lifetimes.
R18.7 | boundary-specific | SYS-04, SYS-02, INP-02, MEM-01 | Validate actual native offsets and available payload extent before accessing a variable tail. Check the admitted size separately if storage must be allocated.
R18.8 | adapted | MEM-01 | Validate sizes for run-time slice allocation. Array lengths are compile-time constants.
R18.9 | inapplicable | — | Temporary Go arrays do not implicitly decay into pointers.
R18.10 | inapplicable | — | Go array pointer types encode a compile-time length.
R19.1 | adapted | DAT-03, MEM-02 | Go copy supports overlap. Review whether writes invalidate a live borrow.
R19.2 | adapted | INP-04, SYS-01 | Encode alternatives explicitly and avoid overlaying memory.
R19.3 | boundary-specific | SYS-03 | SYS-03 triggers native interface review. Checking which variant a foreign producer wrote is a review question beyond the generic ABI obligation.
R20.1 | adapted | IMP-03 | Respect Go import grouping and the required position of a cgo preamble. Ordinary import grouping is independent of compiler directives.
R20.2 | inapplicable | — | Go import paths do not use a C header filename grammar.
R20.3 | inapplicable | — | Go imports do not use angle-bracket header syntax.
R20.4 | inapplicable | — | Keyword substitution by macros is impossible in Go source.
R20.5 | inapplicable | — | Go has no preprocessor name removal operation.
R20.6 | inapplicable | — | Go compiler directives are comments outside macro substitution.
R20.7 | inapplicable | — | Go call arguments are parsed before invocation without textual expansion.
R20.8 | adapted | DOC-04, DEP-06 | Check build constraints and test the selected configurations.
R20.9 | adapted | DEP-06 | Record and exercise expected tags because an unknown Go tag can silently exclude files.
R20.10 | inapplicable | — | Go has no preprocessor stringification or token pasting.
R20.11 | inapplicable | — | There is no interaction between token-pasting and stringification operators in Go.
R20.12 | inapplicable | — | Go does not rescan function arguments for macro replacement.
R20.13 | adapted | DOC-04 | Verify the spelling and placement of compiler and build directives.
R20.14 | inapplicable | — | A Go file uses build constraints without paired conditional compilation blocks.
R20.15 | inapplicable | — | Go source cannot alter reserved preprocessor names.
R21.3 | boundary-specific | MEM-11, MEM-12, MEM-13 | Isolate native allocation, account for its bytes and verify explicit release.
R21.4 | adapted | CTL-05 | Use explicit errors in ordinary flow and bound exceptional nonlocal control transfer.
R21.5 | boundary-specific | SYS-03 | Review runtime interactions with foreign signal handling under the interface policy. GDCS sets no separate signal API prohibition.
R21.6 | adapted | RES-03, RES-04 | Require checked I/O and explicit completion semantics while allowing Go stream APIs.
R21.7 | adapted | INP-01, ERR-01 | Choose numeric parsers with explicit failure results and handle the errors.
R21.8 | adapted | CTL-06 | Keep process termination in the command entry point after cleanup.
R21.9 | inapplicable | — | Typed Go sorting and searching have no C raw-buffer comparator ABI.
R21.10 | adapted | NUM-06 | Use typed durations and elapsed-time operations with explicit bounds.
R21.11 | inapplicable | — | Go has no type-generic mathematical preprocessor header.
R21.12 | boundary-specific | SYS-03 | Document native floating environment dependencies and thread affinity.
R21.13 | boundary-specific | NUM-02, SYS-03 | Validate byte and sentinel ranges before foreign character classification.
R21.14 | boundary-specific | SYS-07, DAT-07 | Review Go-to-native conversions for truncation and test full bounded comparisons across the adapter.
R21.15 | adapted | DAT-03, SYS-02 | Preserve typed copying and check element representation in unsafe adapters.
R21.16 | adapted | DAT-07 | Compare the domain value or an agreed canonical encoding, independent of native padding and incidental bytes.
R21.17 | boundary-specific | SYS-02, SYS-03, SYS-07 | Review the actual bounds and termination contract of foreign buffers before reading.
R21.18 | boundary-specific | INP-02, NUM-02, SYS-02, SYS-07 | Check available bytes, space for termination and length conversion in the adapter.
R21.19 | boundary-specific | SYS-03, MEM-02 | Respect read-only views returned by native library calls.
R21.20 | boundary-specific | DAT-03, MEM-02 | Copy transient foreign results before subsequent calls invalidate them.
R21.21 | adapted | SEC-04 | Use a fixed executable and validate arguments, options and the execution environment. This Go policy permits reviewed process execution.
R21.22 | inapplicable | — | Go uses typed mathematical calls without C type-selection macros.
R21.23 | inapplicable | — | Multiple operands cannot select a C mathematical macro through Go syntax.
R21.24 | adapted | SEC-03 | Use a cryptographic random source when unpredictability is required.
R21.25 | adapted | CON-01, CON-05 | Rely on the Go memory model and typed atomic operations under a documented invariant.
R21.26 | boundary-specific | SYS-03 | A native synchronization API warrants ABI review. Verify any required capabilities of its lock type as a separate adapter check.
R22.1 | direct | RES-01, MEM-12 | Track each successfully acquired resource through cleanup or transfer.
R22.2 | boundary-specific | SYS-03, MEM-12 | Release native storage through the allocator that owns it.
R22.3 | adapted | RES-08 | Coordinate every alias of a published file and account for independent buffered views.
R22.4 | adapted | RES-07 | Carry access guarantees from acquisition to the consumer. A Go method set alone cannot prove access mode.
R22.5 | boundary-specific | SYS-03 | Treat the native stream as an opaque handle in the wrapper. This is advice for the boundary review, beyond the general ownership requirement.
R22.6 | adapted | RES-01, RES-08 | Define when file access ends and when old buffered views must be discarded.
R22.7 | adapted | RES-04 | Keep read counts distinct from error values such as io.EOF.
R22.8 | boundary-specific | SYS-03 | Document the error protocol of the foreign API, including any initialization steps its contract requires. GDCS does not set a generic errno initialization rule.
R22.9 | boundary-specific | SYS-03, ERR-01 | Classify the foreign result by its success contract before translating failure into a Go error. A secondary errno value alone is insufficient.
R22.10 | boundary-specific | SYS-03 | Inspect errno only when the call contract permits it and the result indicates failure.
R22.11 | adapted | CON-03, CTX-06 | Track task completion exactly once while permitting multiple waiters.
R22.12 | adapted | API-05, CON-02 | Preserve synchronization object identity and avoid copying locks in use. Atomic memory ordering is a different property.
R22.13 | adapted | MEM-02, CTX-06 | Keep shared state valid until all workers using it have stopped.
R22.14 | adapted | API-02, CON-02 | Respect the usable zero value of Go locks and construct other state explicitly.
R22.15 | adapted | CTX-06, MEM-12, CON-07 | Join waiters and other users before disposal. Apply external release obligations only to the external-memory profile.
R22.16 | adapted | CON-02 | Make Go lock handoff explicit with exactly one responsible party after cancellation or acceptance.
R22.17 | adapted | CON-02, CON-07 | Review lock state on release and at each wait, including failed try and early exits.
R22.18 | adapted | CON-02 | Review lock acquisition through callbacks and prevent indirect read recursion when a writer can queue.
R22.19 | adapted | CON-07 | Bind each Go condition to its predicate protocol and verify progress through shutdown.
R22.20 | boundary-specific | SYS-03 | Validate native thread-local state and thread affinity before use.
R23.1 | inapplicable | — | Go generic functions require no macro wrapper.
R23.2 | inapplicable | — | Type arguments do not represent runtime C generic-selection expressions.
R23.3 | inapplicable | — | Go generic constraints have no C default association.
R23.4 | adapted | API-06 | Constrain type parameters to the operations meaningful for each allowed type.
R23.5 | inapplicable | — | Go type arguments do not depend on implicit C pointer conversion.
R23.6 | inapplicable | — | Go generic calls rely on type inference and constraints. API-06 covers design and tests but does not reproduce the C selection mechanism.
R23.7 | inapplicable | — | Ordinary instantiation does not expand a macro argument repeatedly.
R23.8 | inapplicable | — | Go type constraints have no ordered C generic-selection labels.
