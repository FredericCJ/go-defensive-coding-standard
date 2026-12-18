<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go Defensive Coding Standard

**Version 5.0.0-rc.3 · MPL-2.0**

## How to use this standard

**GDCS:2027 pilot.** This candidate covers defensive programming in
non-safety-critical Go software. It offers no functional safety rating,
certification or hard real-time guarantee. Independent adoption and
technical review remain open. Treat assurance results as pilot findings.

Apply the directives to first-party Go code, tests, tooling and module metadata.
For each release, identify the revision, modules, supported targets and features.
Record which directives apply and why any others are inapplicable. A finding
belongs to a specific revision, build configuration and scope.

The Go specification defines language semantics. The selected formatter governs
layout. The requirements below set project policy. Reasons and examples explain
the requirements. The paired scenarios illustrate one property at a time.
Code excerpts assume the surrounding declarations, imports and error contracts.

**Mandatory** directives admit no waiver. A disputed result needs independent
evidence of compliance. **Required** directives allow bounded, independently
approved deviations under GOV-02. **Advisory** directives guide judgment and
carry no independent blocking decision.

**Direct** checks verify the named property on the inputs they examine.
**Partial** checks recognize selected patterns and require review of the
remaining cases. **Test** directives need execution evidence from the relevant
environment. **Review** directives require a human decision about design,
contracts or evidence. These categories describe verification methods, separate
from the obligation to comply.

All enabled diagnostics block until resolved or formally handled. An approved
decision must identify its exact scope, the controls that remain and when to
revisit it. Keep unresolved findings and unexecuted checks visible. Require a
clean rerun after narrow, justified suppressions. A successful automated run
supplies only part of a conformity argument.

## Engineering basis

The [MISRA compliance approach](https://misra.org.uk/compliance/) informs the separation of directive
levels, evidence and deviations in GOV. The [SEI CERT C standard](https://www.sei.cmu.edu/library/sei-cert-c-coding-standard-rules-for-developing-safe-reliable-and-secure-systems-2016-edition/)
informs the focus on causes, consequences and safer alternatives in NUM, INP
and SEC. [BARR-C](https://barrgroup.com/free-downloads) informs the focus on readability, maintainability
and portability in SRC, NAM and SYS. Go conventions such as gofmt, explicit
errors, small interfaces and cancellation determine the concrete choices.
These are original Go policies. This document makes no claim of certification
or conformance to a C standard.

## Reference checks

1. Select Go 1.26.12 or 1.27.5 for a compatible module. Preserve the declared
   language version. Use gofmt and standalone goimports v0.54.0 built with
   Go 1.26.12 for modules declaring Go 1.26 or earlier and Go 1.27.5 for
   modules declaring Go 1.27. An explicit build constraint requiring Go 1.27
   selects the 1.27.5 formatters for that file even in an older module.
   Record unsupported versions as gaps. Outside a module, start with the
   active runner's gofmt. A Go 1.26 compiler cannot validate Go 1.27 code.
2. Provision golangci-lint 2.16.0 and govulncheck v1.11.0. Verify tool provenance
   and checksums. Run `gdcs test-profile` after installation and
   whenever a pin or check changes.
3. Run `gdcs check --layout` from a complete Git checkout.
   The inventory covers present tracked and non-ignored untracked inputs.
   The checker skips vendor and testdata directories. Review excluded paths,
   ignored sources and submodules separately. Check generated Go layout and
   reproduce the output. The profile excludes marked generated code from lint
   and import checks.
4. Run `gdcs check` in a disposable, isolated environment
   with an approved vulnerability database. The native path checks each module
   with workspace and toolchain switching disabled, verifies metadata and
   dependencies, checks imports, lints, builds, runs ordinary and race tests
   and scans for vulnerabilities. Supply a supported race target and cgo
   toolchain. Record scan time and database provenance.
5. Repeat with the required targets and build tags. A cross-build omits
   test execution. Add native or host execution, integrated workspace tests,
   fuzzing, peer validation, ABI probes and domain checks where relevant.
   Reconcile evidence with the review checklist and deviation register before
   claiming conformity. Never supply release credentials to project-controlled
   builds or tests.

## Applying the fifth edition

This edition preserves the 165 identifiers and levels of v4.0.0. Reassess
scope and each revised obligation. A prior approval covers only its recorded
edition and subject. Begin with **baseline**. Add **service** for network
services, **open-source** for public projects, **distribution** for shipped
software, **memory-sensitive** for
constrained workloads and **external-memory** for native allocation or mapping.
Apply the union for each variant. Add duties triggered by actual behavior,
including optional targets, build tags and delegated services. An offline
importer updating account balances must address SEC-10 even without a listener.
Review any exclusion against independent evidence.

The register, this guide and
[Release assessments and assurance claims](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.3/assurance/)
set the obligations. Read imperatives and SHALL as binding at the stated
level. SHOULD expresses guidance and MAY grants permission. A claim
prerequisite cannot be waived while retaining the claim. Identify each
independently failing duty within a compound entry in the review record.
An exception for one duty leaves the others in force.

A **rule** addresses a property of an implementation. A **directive** requires a
broader engineering decision or process. Analysis can be decidable for a stated
input, partial for recognized patterns, empirical for measured behaviour or a
matter of judgment. Scope identifies the smallest useful review context.
Risk ratings are editorial estimates of consequence, likelihood and cost of
repair. Reassess them for the deployment. They confer no waiver or additional
obligation.

The source comparison distinguishes direct transfers, adaptations, boundary
cases, inapplicable C mechanisms and unresolved gaps. For example, the Go
formatter fixes brace placement, validated conversions protect numeric ranges
and explicit ownership replaces blanket restrictions on allocation. The
separate cross-reference register records every disposition and its rationale.
The MISRA C:2025 identifiers and topics were checked privately against the
publisher edition. The Go interpretations are project decisions. Source
exceptions and categories do not define GDCS obligations or grant waivers.
Security mappings describe supporting practices.
Review each external control against its own evidence.

Use version 5 of the project manifest and evidence packet for a configuration
assessment. Protect approvals independently of the assessed code. Bound
external adapters even without a workload profile. Test hard limits per trial
and predeclare statistical targets. Preserve the first attempt and all retries.

For a release assessment, freeze the supported matrix and evidence plan
before execution. Use `gdcs aggregate` to reconcile signed variant results.
Resolve every blocking finding and evidence gap. Verify the subject, scope
and remaining human obligations independently before promotion. A deployment
claim also needs observations from the stated environment and period.

## SRC · Source files and editors

Editors should preserve program data. Check the bytes on disk as well as the layout a developer sees.

### SRC-01 · Encoding

**Mandatory · Direct** — Go sources and module or workspace metadata

Save Go source and metadata as UTF-8 without a byte order mark, NUL bytes or carriage returns.

**Assessment** — Rule · repository · decidable · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A leading mark or hidden carriage return can make two editors disagree about the bytes under review.

**Example** — A Unicode comment uses ordinary UTF-8.

**Pitfall** — A generator adds a BOM to each Go file.

**Evidence** — gdcs check · byte checks · B02, B34

**Limits** — The byte check cannot spot visually confusable text.

### SRC-02 · Line endings

**Mandatory · Direct** — Go sources and module or workspace metadata

Use LF and exactly one final LF in every nonempty Go source or metadata file. Reject empty source files and manifests. Allow empty checksum files.

**Assessment** — Rule · repository · decidable · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A missing last newline produces noisy diffs and can join records during concatenation.

**Example** — A nonempty go.sum ends in exactly one LF.

**Pitfall** — A generator appends a blank line after the last record.

**Evidence** — gdcs check · byte checks · B02, B34

**Limits** — An empty checksum file can be valid even though an empty module manifest cannot.

### SRC-03 · Indentation bytes

**Required · Direct** — Indentation in Go files

Indent Go blocks with one hard tab per level. Preserve the spaces that gofmt chooses for alignment. Never expand leading tabs to spaces.

**Assessment** — Rule · repository · decidable · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A reviewer can compare nested control flow across packages without mentally adjusting for different indentation styles.

**Example** — Keep the leading tab in a function body.

**Pitfall** — An editor converts the leading tab to eight spaces.

**Evidence** — gofmt · file comparison · B02, B34

**Limits** — Whitespace in a raw string is data.

### SRC-04 · Tab stops

**Required · Review** — Editors used for Go review

Configure a fixed-width editor with tab stops every eight columns. One tab advances to the next stop. Eight columns is the shared display policy.

**Assessment** — Directive · repository · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — The same tab can conceal an extra nesting level on a narrow display.

**Example** — Set the Go buffer to eight-column tab stops.

**Pitfall** — A reviewer aligns comments by eye with two-column tabs.

**Evidence** — EditorConfig · inspect editor · B02, B34

**Limits** — EditorConfig support varies by client.

### SRC-05 · Literal whitespace

**Required · Review** — Editors and automated source filters

Disable generic whitespace trimming on save for Go files. A trailing space in a multiline raw string can be data. Remove accidental whitespace outside literals with the formatter.

**Assessment** — Directive · repository · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A generic cleanup pass can change a wire fixture embedded in a raw string.

**Example** — Compare a multiline test value byte for byte after saving.

**Pitfall** — A pre-commit hook strips the final space from each literal line.

**Evidence** — EditorConfig · diff review · B02, B34

**Limits** — Formatting cannot reconstruct lost data.

### SRC-06 · Line length

**Advisory · Review** — Prose and expressions in Go source

Aim for 80 display columns after tab expansion. Break at logical boundaries. Preserve readable identifiers, links, directives and test values when wrapping would obscure meaning.

**Assessment** — Directive · repository · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Short lines leave room for side-by-side review and diagnostic annotations.

**Example** — Break a call at argument boundaries.

**Pitfall** — A reviewer scrolls horizontally through a chain of unrelated conditions.

**Evidence** — Editor ruler · review · B02, B34

**Limits** — A long URL or directive may need an uninterrupted line.

**EditorConfig for source and manifests**

```ini
[{*.go,go.mod,go.work}]
charset = utf-8
end_of_line = lf
insert_final_newline = true
indent_style = tab
indent_size = tab
tab_width = 8
trim_trailing_whitespace = false
```

The supplied file also protects fixtures and gives checksum files their own section. Set an editor ruler separately.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [02 gofmt command and flags](https://pkg.go.dev/cmd/gofmt) · [03 EditorConfig specification](https://spec.editorconfig.org/) · [04 Go formatter implementation and tab width](https://go.dev/src/cmd/gofmt/gofmt.go) · [05 Go command reference](https://pkg.go.dev/cmd/go) · [41 Git attributes and line endings](https://git-scm.com/docs/gitattributes)

## FMT · Braces and layout

Go inserts semicolons at certain line breaks. Moving a brace can change parsing before a formatter gets a chance to run.

### FMT-01 · Canonical output

**Mandatory · Direct** — All inventoried Go files including generated output

Run the selected gofmt on whole files, including tests and generated Go. Require both a successful exit and an empty path list from gofmt -l. Record the formatter selected for each file under DEP-01.

**Assessment** — Rule · file · decidable · baseline. Severity low, likelihood likely, repair cost low.

**Rationale** — The formatter can list a changed file and still finish successfully.

**Example** — The formatter exits successfully and lists no paths.

**Pitfall** — A script checks only the process status.

**Evidence** — gdcs check · gofmt · B02, B34

**Limits** — The formatter checks syntax and layout. Type checking needs a build.

### FMT-02 · Opening braces

**Mandatory · Direct** — Go declarations and control headers with a body

Place the opening brace on the same line as the end of the declaration or control header, including after a multiline parameter list. Preserve gofmt output around comments.

**Assessment** — Rule · file · decidable · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Go can insert a semicolon at a line break after a closing parenthesis.

**Example** — End a multiline function signature with a closing parenthesis and opening brace together.

**Pitfall** — A function body starts with a brace on the line after its signature.

**Evidence** — Go parser · gofmt · B02, B34

**Limits** — Parser errors can stop formatting before the formatter reports a layout difference.

### FMT-03 · Closing braces

**Mandatory · Direct** — Closing braces and alternatives in Go

Align a closing brace with its opening construct as gofmt does. Keep a following else on the same line as the closing brace.

**Assessment** — Rule · file · decidable · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A line break after a closing brace can terminate the statement before its alternative.

**Example** — Keep the transition between branches on one line.

**Pitfall** — An else starts the line after the closing brace.

**Evidence** — Go parser · gofmt · B02, B34

**Limits** — Inline comments can affect spacing. Keep the formatter’s spelling.

### FMT-04 · Spacing and labels

**Required · Direct** — Go expressions, labels and branch bodies

Keep formatter output for operators, calls, literals and comments. Align case and default with switch or select and indent the case body one level.

**Assessment** — Rule · file · decidable · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Predictable indentation distinguishes branch boundaries from nested work.

**Example** — Indent the statements under a switch case once.

**Pitfall** — A manually aligned case label leaves the body at the same indentation.

**Evidence** — gofmt · B02, B34

**Limits** — Formatter output can change across toolchain releases.

### FMT-05 · Statement layout

**Required · Partial** — Handwritten Go statements

Use one ordinary statement per line and expand control bodies over multiple lines. Omit redundant parentheses and explicit statement separators. Keep separators in control headers and parentheses that clarify precedence.

**Assessment** — Rule · file · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Separate statements allow precise diagnostics, breakpoints and review comments.

**Example** — Put the validation failure and the next operation on separate lines.

**Pitfall** — An entire sequence of state changes occupies one line.

**Evidence** — gofmt · review compact forms · B02, B34

**Limits** — The formatter can preserve intentionally compact forms.

### FMT-06 · Wrapped lists

**Required · Partial** — Multiline calls and composite literals

For long argument lists and composite literals, put one logical item per line, add the trailing comma and close on its own line. Keep related short items together only when the grouping is clear.

**Assessment** — Rule · file · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A final comma makes a later insertion a one-line diff and avoids automatic semicolon insertion.

**Example** — List each option on its own line and add a comma to the last one.

**Pitfall** — A long argument list obscures which timeout belongs to which operation.

**Evidence** — Go parser · gofmt · review · B02, B34

**Limits** — A human decides whether several tokens represent one logical item.

**Brace placement in a function and a branch**

```go
func nonnegative(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
```

A newline after the closing parenthesis of the signature can introduce an implicit semicolon before the opening brace.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [02 gofmt command and flags](https://pkg.go.dev/cmd/gofmt) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)

## IMP · Files, packages and imports

A package boundary should make dependencies and ownership easy to see in a diff.

### IMP-01 · File names

**Required · Review** — Names of source and test files

Use short lowercase filenames with underscores between words. Reserve _test.go for tests. Respect target-specific suffixes such as _linux.go, _arm64.go and _linux_arm64.go.

**Assessment** — Directive · package · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Go selects files according to suffixes, tags and the build environment.

**Example** — Use clock_linux_test.go for a Linux-only clock test.

**Pitfall** — A portable clock implementation lives in clock_linux.go by accident.

**Evidence** — Review · target file list · B09, B34

**Limits** — Inspect the selected file list for every shipped target.

### IMP-02 · Package names

**Required · Partial** — Ordinary packages and their exported names

Choose short lowercase package names without underscores, except for the conventional external test suffix. Prefer a domain term over util. Avoid repeating the package name in exported symbols.

**Assessment** — Rule · package · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — The package name is visible at every qualified call site.

**Example** — A package named frame exposes a Decoder.

**Pitfall** — A package named util exposes a FrameUtilityManager.

**Evidence** — revive · var-naming, exported · B03, B34

**Limits** — External test packages use the conventional _test suffix.

### IMP-03 · Import groups

**Required · Partial** — Go import blocks

Group ordinary imports in one declaration and separate standard library paths from other paths by a blank line. Use the selected goimports to sort them. Review inferred imports. Keep any cgo preamble with its own import.

**Assessment** — Rule · package · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A separate group helps reviewers notice the introduction of a dependency.

**Example** — Place the standard library before a blank line and the project packages.

**Pitfall** — An editor imports a similarly named dependency without review.

**Evidence** — standalone goimports · dependency review · B03, B34

**Limits** — Formatter versions can disagree about valid Go indentation. Use standalone goimports built for the selected formatter version.

### IMP-04 · Import exceptions

**Required · Partial** — Aliases, dot imports and imports for side effects

Avoid dot imports. Document the reason for each blank import at the import site, including registration or embedding. Use aliases to resolve collisions or clarify a misleading name.

**Assessment** — Rule · package · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Imports can introduce names and alter program initialization without an explicit call.

**Example** — Document the driver registered by an import for side effects.

**Pitfall** — A dot import hides which package defines an identifier.

**Evidence** — revive · dot-imports, blank-imports · B03, B34

**Limits** — A comment alone cannot establish that a side effect is safe.

### IMP-05 · Go metadata

**Required · Partial** — Modules and workspaces

Keep go.mod and go.work in the format emitted by their Go edit commands. Let Go own checksum records. Reject unexplained module metadata changes.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Formatting and dependency resolution are separate sources of metadata changes.

**Example** — Inspect the tidy diff before accepting a new transitive module.

**Pitfall** — A build silently rewrites a replacement in go.mod.

**Evidence** — gdcs check · edit -print, tidy -diff · B02, B08, B34

**Limits** — An edit command cannot establish that the dependency is trustworthy.

### IMP-06 · Fixtures and generated files

**Required · Review** — Generated sources, repository scaffolds and byte-sensitive test data

Keep byte-sensitive examples under testdata. Preserve the standard generation marker on generated Go files. Never hide handwritten code behind it. Review marker disagreements between tools. Change the generator and reproduce its output. Version generators, templates, scaffolds and inputs. Regenerate a representative instance for each supported variant after changes. Check build constraints, notices and formatting.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A generator can undo a manual fix, and an exclusion can hide first-party behavior. A stale scaffold multiplies errors across otherwise unrelated packages.

**Example** — A template test builds both the native file and its fallback and compares their notices.

**Pitfall** — A new package copies an obsolete platform build tag from an unmanaged skeleton.

**Evidence** — Diff review · regenerate and compare · Rebuild each template variant and compare its reviewed output · B02, B11, B26, B34

**Limits** — Confirm excluded paths during review even when the inventory passes. A one-off handwritten file needs no template. Check changed generators even when a generated file is excluded from style checks.

**Deterministic metadata checks**

```sh
go mod edit -print go.mod
go work edit -print go.work
go mod tidy -diff
```

Use explicit paths when several modules share a workspace. The runner compares the printed bytes with the file, without writing the result.

Sources · [02 gofmt command and flags](https://pkg.go.dev/cmd/gofmt) · [05 Go command reference](https://pkg.go.dev/cmd/go) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [42 goimports command](https://pkg.go.dev/golang.org/x/tools/cmd/goimports)

## NAM · Identifiers and declarations

Names convey visibility, units and ownership. Look at a name as callers will read it.

### NAM-01 · Word boundaries

**Required · Partial** — Go declarations and initialisms

Use MixedCaps for exported identifiers and mixedCaps for unexported identifiers, including constants. Spell familiar initialisms consistently within names.

**Assessment** — Rule · file · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Consistent capitalization makes related API names easy to find.

**Example** — Use HTTPClient and userID in related APIs.

**Pitfall** — A package mixes HttpClient, HTTPServer and userId.

**Evidence** — revive · var-naming · B03, B34

**Limits** — A linter has a finite initialism list.

### NAM-02 · Scope and units

**Required · Review** — Identifiers describing state or measurements

Use short locals only in small scopes. Name the role of persistent state. Give unit-bearing values a unit type or an explicit suffix such as lengthBytes or rateHz.

**Assessment** — Directive · file · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Plain numeric values cannot express their units in the type system.

**Example** — A timeout uses time.Duration and a length uses lengthBytes.

**Pitfall** — A persistent integer called t alternates between seconds and milliseconds.

**Evidence** — Review · dimensional meaning · B04, B34

**Limits** — Review the producer and consumer together.

### NAM-03 · Shadowing

**Required · Partial** — Nested scopes and short declarations

Do not hide built-ins, imported packages or live outer bindings. Check the scope of := carefully in branches, especially for an outer err used after the branch.

**Assessment** — Rule · file · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A shadowed error can let a function report success after a failed operation.

**Example** — Assign a result to the error inspected after a branch.

**Pitfall** — A nested short declaration creates a second error that the caller never receives.

**Evidence** — predeclared · govet/shadow · revive · B03, B34

**Limits** — Shadow analysis can miss an outer binding referenced indirectly.

### NAM-04 · Receivers

**Required · Partial** — Methods of a given receiver type

Use the same short receiver name across methods of a type. Avoid this, self and unnecessary receiver-name changes. Explain variations in pointer versus value semantics.

**Assessment** — Rule · file · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Consistent receiver names make ownership and mutation easier to follow.

**Example** — Methods on Buffer use b and document any copying.

**Pitfall** — Methods on one type alternate between unrelated receiver names.

**Evidence** — revive · receiver-naming · B03, B34

**Limits** — Pointer and value receivers can coexist for a documented reason.

### NAM-05 · Error names

**Required · Partial** — Error variables, types and messages

Use the Err or err prefix for sentinel variables and the Error suffix for error types. Start ordinary error messages in lowercase and omit terminal punctuation.

**Assessment** — Rule · file · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Callers often add context around an existing error.

**Example** — Expose ErrTooLarge and return a message such as frame too large.

**Pitfall** — A lower layer returns a capitalized sentence ending in punctuation.

**Evidence** — revive · error-naming, error-strings · B03, B34

**Limits** — Proper nouns and standard initialisms may need capitals.

### NAM-06 · Definitions and constants

**Advisory · Review** — Local declarations, related constants and file-level declaration groups

Group related declarations. Replace repeated domain literals with typed names. Keep obvious arithmetic identities local. Declare variables close to the first meaningful use. Order file-level groups by their purpose and dependencies. Keep a type near its constructor and operations where practical. Preserve initialization semantics when moving declarations.

**Assessment** — Directive · file · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A name can reveal why two limits must change together. A mechanical sort can change the execution order of independent package initializers with effects.

**Example** — The decoder, its constructor and its constants form a coherent group. Startup dependencies are explicit.

**Pitfall** — Alphabetizing unrelated declarations silently changes the order in which two callbacks register.

**Evidence** — Review · declaration site · Review declaration groups and compare initialization traces where order matters · B04, B26, B34

**Limits** — A single constant for unrelated equal values creates accidental coupling. No fixed file layout is imposed. Move effectful sequencing into explicit initialization under API-03.

**Names as callers see them**

```go
// Options bounds the work accepted by a decoder.
type Options struct {
	Timeout       time.Duration
	MaxFrameBytes uint32
}

// ErrTooLarge indicates that a frame exceeds the configured limit.
var ErrTooLarge = errors.New("frame too large")
```

A deadline is an instant. A timeout is a duration. Using distinct types prevents many accidental substitutions.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [43 Revive rule descriptions](https://github.com/revive-lint/revive/blob/master/RULES_DESCRIPTIONS.md) · [44 Go vet analyzers](https://pkg.go.dev/cmd/vet) · [50 Barr Group Embedded C Coding Standard](https://barrgroup.com/free-downloads)

## DOC · Documentation and directives

A caller should be able to use an API correctly without opening its implementation.

### DOC-01 · Documentation comments

**Required · Partial** — Public declarations and package comments

Document each package and exported declaration, including methods, variables and constants. Begin with the declared name or an appropriate group sentence. Use complete sentences.

**Assessment** — Rule · file · partial · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Readers use generated documentation without the surrounding implementation.

**Example** — Begin the comment on Decode with its name and behavior.

**Pitfall** — An exported method has only an internal TODO comment.

**Evidence** — revive · exported, package-comments · B03, B34

**Limits** — A naming check cannot assess the truth of a contract.

### DOC-02 · Caller obligations

**Required · Review** — Contracts callers rely on

State zero-value behavior, units, accepted ranges, nil handling, ownership and concurrency guarantees where relevant. Identify blocking and cancellation behavior, errors callers can inspect, usable partial results and any visible effects after failure.

**Assessment** — Directive · file · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An omitted lifetime can turn a borrowed slice into corrupted state when a buffer is reused.

**Example** — Document that the view expires at the next read.

**Pitfall** — A caller caches a slice backed by a shared scratch buffer.

**Evidence** — API review · generated documentation · B04, B34

**Limits** — Exercise the documented boundaries and inspect actual consumers.

### DOC-03 · Explanatory comments

**Advisory · Review** — Comments on invariants and workarounds

Explain invariants, algorithms, non-obvious costs and the reason for a workaround. Remove obsolete comments and dead code. Link temporary changes to an issue and an owner.

**Assessment** — Directive · file · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Comments that describe intent help maintainers judge a future change.

**Example** — Explain why an upper bound must leave space for the header.

**Pitfall** — A workaround has an unexplained permanent TODO.

**Evidence** — Review · check referenced issue · B10, B34

**Limits** — An issue link may go stale. Record the invariant locally.

### DOC-04 · Directives

**Required · Partial** — Compiler, build, generation and embedding directives

Use documented compiler and build directives in their prescribed locations. Keep a blank line after build constraints. Treat generator commands, embedded files and linker directives as reviewed build inputs.

**Assessment** — Rule · file · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A directive can change the selected implementation or the bytes shipped in the binary.

**Example** — Review an embedded file list along with the directive.

**Pitfall** — A build change includes a private fixture through a new wildcard.

**Evidence** — gocheckcompilerdirectives · staticcheck · govet · B03, B11, B34

**Limits** — During B03 calibration the checker recognized the misspelled generator directive with command arguments but missed the same typo alone.

### DOC-05 · Executable examples

**Required · Review** — Examples of nontrivial exported behavior

Add examples for nontrivial public contracts. Include deterministic expected output or exercise the same example in a test. Keep examples free of live credentials and external service dependencies.

**Assessment** — Directive · file · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A checked example exposes drift between documentation and an API.

**Example** — Use a deterministic Example function with expected output.

**Pitfall** — A published example depends on a live service and silently stops working.

**Evidence** — go test · example review · B04, B34

**Limits** — An example without output may compile without running.

### DOC-06 · Compatibility

**Required · Review** — Changes affecting existing callers

Document changes to observable behavior, including error wrapping, serialization, ordering, aliasing and concurrency guarantees. Test promised compatibility with representative consumers and stored data. Mark obsolete exported APIs with a Deprecated: paragraph and a migration path.

**Assessment** — Directive · file · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Behavior can change while the public Go signature remains identical.

**Example** — Document a change in the errors visible through unwrapping.

**Pitfall** — A new decoder silently accepts inputs that callers expect it to reject.

**Evidence** — API diff · consumer tests · B10, B34

**Limits** — Signature comparison alone misses semantic changes.

### DOC-07 · Domain vocabulary

**Advisory · Review** — Project-specific abbreviations in names, interfaces or operational guidance

Prefer clear terms. Define an unfamiliar abbreviation at first public use or link a maintained glossary. Qualify terms whose meaning differs across packages.

**Assessment** — Directive · package · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — A single abbreviation can denote a duration in one subsystem and a count in another.

**Example** — Package documentation expands TTI and states that its unit is milliseconds.

**Pitfall** — Two exported APIs use TTI for different quantities without context.

**Evidence** — Sample public names, examples and runbooks against the package vocabulary. · B26, B34

**Limits** — Standard Go names, local idioms and widely understood acronyms need no glossary entry.

### DOC-08 · State and ownership transitions

**Required · Review** — Multi-stage protocols where cancellation, retry, re-entry or concurrent events can change allowed operations or ownership

Maintain a transition table, diagram or executable model naming initial and terminal states, guards, effects, owners and rejected events. Include cancellation and indeterminate outcomes when the protocol permits them. Link each transition and forbidden outcome to a test or reviewed invariant. Update the model with the code. For degraded modes, name entry and exit guards, permitted work, exhaustion action and the authority that restores normal service.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A successful path can hide a second release or late commit during shutdown.

**Example** — A drain table rejects new work, retains current borrowers and moves to closed after the last return.

**Pitfall** — A diagram shows only open and closed while cancellation can leave work in flight.

**Evidence** — Compare the model with handlers. Exercise an accepted, a rejected and an interrupted transition for each relevant state. · B26, B34, B40, B41

**Limits** — A short table in a package comment is sufficient. Leave straight-line code outside scope.

**An ownership contract**

```go
// Payload returns the frame body without copying it.
// The result aliases frame and is valid until frame changes.
// Payload returns ErrShortFrame for a truncated header.
func Payload(frame []byte) ([]byte, error) {
	if len(frame) < headerSize {
		return nil, ErrShortFrame
	}
	return frame[headerSize:], nil
}
```

The comment tells the caller what it may retain, what it must keep alive and how to distinguish failures.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [11 Go documentation comments](https://go.dev/doc/comment) · [23 Go memory model](https://go.dev/ref/mem) · [24 Context propagation and cancellation](https://pkg.go.dev/context)

## API · Interfaces and package design

Give every object a clear owner. Keep state, dependencies and initialization visible to readers and tests.

### API-01 · Interfaces

**Required · Review** — Interface boundaries

Define small interfaces at the point of consumption. Require only methods the caller uses. Return concrete implementations unless callers need interchangeable behavior.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A small consumer contract keeps unrelated methods out of tests and adapters.

**Example** — Accept io.Reader when only Read is needed.

**Pitfall** — A parser requires a complete storage service for a single read.

**Evidence** — Review · demonstrate consumers · B10, B34

**Limits** — Review the needs of actual users before extracting an interface.

### API-02 · Zero values

**Required · Review** — Constructors, zero values and partial initialization

Provide a usable zero value when practical. Otherwise require a constructor that checks invariants before returning an object. Document whether a failed call can return partial data.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A partially initialized object can survive a failed constructor if the caller retains it.

**Example** — A buffer accepts writes immediately after declaration.

**Pitfall** — A zero-valued writer dereferences an undocumented missing resource.

**Evidence** — Review · zero-value and invalid-input tests · B04, B34

**Limits** — Some types genuinely require external resources.

### API-03 · Initialization

**Required · Partial** — Package initialization, registration, lazy construction and reload

Avoid init functions. Keep package initialization deterministic and free of network, filesystem, environment and goroutine side effects. Pass dependencies through explicit construction. Record a deviation for unavoidable registration through init. Publish a usable generation only after all dependencies pass validation. For lazy or reloadable state, define failure, cleanup, retry ownership and whether an older generation remains authorized. Completion of a once-only call alone cannot establish readiness.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Imported packages initialize before the application can configure logging, cancellation or retries.

**Example** — Create a database connection in an explicit startup function.

**Pitfall** — A package connects to a service during import.

**Evidence** — gochecknoinits · initializer review · B03, B07, B34, B36

**Limits** — Package variable initializers can perform the same hidden work as init.

### API-04 · Mutable globals

**Required · Review** — Mutable shared state

Keep writable state inside an owner. Do not reassign sentinel errors or expose mutable package collections. Synchronize necessary shared state and explain its lifetime.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An exported map lets clients change invariants without the owner’s synchronization.

**Example** — Return a snapshot of a private configuration map.

**Pitfall** — A caller can overwrite entries in a global dispatch table.

**Evidence** — Review · ownership and race tests · B05, B34

**Limits** — A shallow copy can still share nested objects.

### API-05 · Method sets

**Required · Partial** — Method sets and noncopyable state

Use pointer receivers for identity, mutation and noncopyable fields. Do not copy synchronization primitives after use. Check important interface contracts at compile time.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A value receiver copies its receiver and can separate a lock from the data it protects.

**Example** — Use a pointer receiver and check the interface assignment at compile time.

**Pitfall** — A value receiver copies a mutex in active use.

**Evidence** — Review · compiler assertions · govet/copylocks · B03, B05, B34

**Limits** — Static analysis cannot infer every object’s identity contract.

### API-06 · Generic APIs

**Advisory · Review** — New generic types and functions

Use a type parameter when it removes real duplication and the operation has a clear type-independent contract. Prefer the narrowest useful constraints. Test multiple concrete types and include interface arguments when admitted by the contract.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — The constraint describes the operations available to every instantiation.

**Example** — Use a comparable constraint for a key search that needs equality.

**Pitfall** — An unconstrained parameter leads to a series of runtime assertions.

**Evidence** — Review · instantiations · B04, B34

**Limits** — A comparable constraint can admit an interface holding an uncomparable value. Apply DAT-04 and DAT-07 before using equality or hashing.

### API-07 · Unused parameters

**Required · Partial** — Body-bearing functions, methods and closures written by the project

Remove unused input parameters where the signature can change. For a constrained signature, leave unused inputs unnamed or use the blank identifier. Record why the input may be ignored when it carries a caller obligation. Never discard a promised control such as a deadline or size limit.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood likely, repair cost low.

**Rationale** — An unused argument can make an API appear to enforce a limit it ignores.

**Example** — A callback uses the data argument and names its unneeded event index with the blank identifier.

**Pitfall** — A decoder assigns its limit parameter to the blank identifier and accepts arbitrarily long records.

**Evidence** — gdcscheck · Inspect parameter objects and captures, then review each constrained signature and any dummy reference against its contract. · B26, B34

**Limits** — Keep exported compatibility, interface, ABI and callback signatures. Exclude bodyless declarations. A reference alone does not demonstrate meaningful use. Check inactive tags and generated cgo translations separately.

**Compile-time interface check**

```go
// Flusher writes pending data to its destination.
type Flusher interface {
	Flush() error
}

var _ Flusher = (*Writer)(nil)
```

The assignment checks that a pointer to Writer implements Flusher. No object or method call is needed.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [66 Type and object information](https://pkg.go.dev/go/types)

## CTL · Control flow and restrictions

Make each exit and exceptional path visible. Treat invalid states as an expected input to boundary code.

### CTL-01 · Explicit flow

**Required · Partial** — Branches, exits and error returns

Return explicit values. Deal with errors early and keep the success path shallow. Remove accidental empty blocks, unreachable paths and meaningless assignments.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An early guard lets readers follow the normal path without tracking a stack of conditions.

**Example** — Return an explicit error before decoding an invalid frame.

**Pitfall** — A long function exits with a bare return after reassigning a named error.

**Evidence** — revive · govet · ineffassign · unused · B03, B34

**Limits** — Linters cannot tell whether an early return is the right policy.

### CTL-02 · Jumps and switches

**Required · Review** — Loops, switches and labels

Avoid goto and fallthrough. Combine equivalent cases. Prefer a labeled break to a flag for leaving nested loops when the label makes the destination clear.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Implicit control transfer can bypass validation or duplicate state transitions.

**Example** — Combine two labels that share a case body.

**Pitfall** — A switch uses fallthrough and reordering cases changes which validation runs.

**Evidence** — Control-flow review · B07, B34

**Limits** — A labeled break may be the clearest exit from nested loops.

### CTL-03 · Enumerations

**Required · Partial** — Named sets of constants used as mutually exclusive states

For switches that dispatch on a named set of mutually exclusive states, handle each distinct declared value and provide a safe default for unknown inputs. Explicitly document the treatment of aliases and combinations of flags.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An unrecognized external value and a newly declared state need separate treatment.

**Example** — List every named state and reject unrecognized values in a default branch.

**Pitfall** — The default silently absorbs a newly added state.

**Evidence** — exhaustive · iotamixing · review · B03, B07, B34

**Limits** — Bit masks and aliases are distinct from sets of mutually exclusive states.

### CTL-04 · Termination

**Required · Partial** — Loops, recursion and background services

Define a termination condition for loops, iterators and recursive calls. Bound input-driven recursion. Stop yielding when the consumer declines another value. Release iterator resources on early exit. Provide an interruptible shutdown path for long-lived service loops.

**Assessment** — Rule · package · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — An input can drive recursion until stack exhaustion even when each call terminates in isolation.

**Example** — Enforce a maximum depth on a recursive decoder.

**Pitfall** — A service waits forever for a channel that nobody closes.

**Evidence** — revive/unconditional-recursion · stress tests · B03, B06, B07, B34

**Limits** — Simple recursion checks cannot prove termination across calls.

### CTL-05 · Panics and recovery

**Required · Partial** — Panic, recovery and calls that can panic

Require an approved deviation for direct panic or recover. Recover only in a deferred function within the affected goroutine at a documented containment boundary. Return errors for invalid external input. Review calls to panic-capable APIs such as Must helpers.

**Assessment** — Rule · package · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — An ordinary input error should stay local and preserve caller control over recovery.

**Example** — Return a typed validation error and discard incomplete state.

**Pitfall** — A decoder calls panic for a truncated record.

**Evidence** — forbidigo · panic-path review · B03, B07, B34

**Limits** — A direct call checker cannot detect every panic in dependencies or a bounds failure.

### CTL-06 · Process termination

**Required · Partial** — Process exit and diagnostic functions

Only the command entry point may decide an exit status. Finish cleanup first. Library functions return errors. Do not use built-in debug printing or fatal logging to bypass cleanup.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood unlikely, repair cost moderate.

**Rationale** — Immediate termination skips deferred cleanup in the process.

**Example** — Run cleanup in a function that returns a status to main.

**Pitfall** — A library calls a fatal logger after opening an output file.

**Evidence** — revive/deep-exit · forbidigo · gocritic · B03, B04, B07, B34

**Limits** — Wrappers can conceal an exit from a direct call checker.

### CTL-07 · Order of dependent effects

**Required · Review** — Expressions, assignments, returns and initializers with interacting reads or mutations

Ensure that all evaluation orders permitted by Go preserve the intended result and visible effects. Sequence conflicting operations in separate statements when the result would otherwise depend on an unspecified order. Include aliases and indirect mutations.

**Assessment** — Rule · package · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — The order between an ordinary read and a call that changes its source can affect the result even in one goroutine.

**Example** — Save start from p.offset in a statement before calling p.take(), which advances the cursor.

**Pitfall** — Use start, field := p.offset, p.take() and assume start always has the old value.

**Evidence** — Review read and write sets and alias paths. Test the intended snapshot before and after mutation. · B25, B34

**Limits** — Preserve Go guarantees for calls, receives and assignment stores. Observing one compiler result cannot prove portability.

### CTL-08 · Conditional and implicit evaluation

**Required · Test** — Effects in guards, size expressions, range expressions, select operands and deferred calls

Place required work where it executes the intended number of times on every relevant path. Keep effects out of unevaluated operands. In guards and short-circuit expressions permit only intentionally conditional effects. Account for evaluation at select entry and defer registration.

**Assessment** — Rule · package · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Skipping cleanup and reserving a resource for a send that never happens both violate lifecycle contracts.

**Example** — Acquire a buffer explicitly and arrange its return on both the send and cancellation paths. Use a nil guard before validation.

**Pitfall** — Expect unsafe.Sizeof(next()) to advance a cursor, or place essential cleanup on the right of a successful logical OR.

**Evidence** — Count effects and inspect final state on both guard outcomes, unchosen sends, deferred returns and unevaluated operands. · B25, B34

**Limits** — An ordinary call in len or cap can cause evaluation. Check constant status and type information. A select receive assignment target is evaluated only for its chosen clause.

### CTL-09 · Readable switch structure

**Advisory · Review** — Handwritten Go expression and type switches

Prefer a final default when present. Prefer an if for a single ordinary condition with no other branch. Keep a switch when type binding, grouped cases, deliberate failure-first structure or dispatch semantics make it clearer.

**Assessment** — Rule · file · judgment · baseline. Severity low, likelihood possible, repair cost low.

**Rationale** — Predictable placement makes exceptional paths easier to find without encouraging empty cases.

**Example** — An expression switch lists named states followed by its fallback. A type switch retains a useful binding.

**Pitfall** — An unremarkable fallback separates two related cases without explanation.

**Evidence** — Review switch purpose, branch order and any fallthrough before suggesting a change. · B25, B34

**Limits** — Do not require a default, add dummy cases, reorder effects or rewrite select. Keep CTL-02 and CTL-03 independent.

**Detecting new states**

```go
switch state {
case idle:
	return start()
case running:
	return ErrBusy
default:
	return ErrInvalidState
}
```

If a third distinct state is introduced, the checker should report a missing case. A runtime value can still lie outside all named constants.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [06 Effective Go](https://go.dev/doc/effective_go) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [14 golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/) · [15 Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive) · [23 Go memory model](https://go.dev/ref/mem) · [45 Go Critic checker catalogue](https://go-critic.com/overview.html) · [66 Type and object information](https://pkg.go.dev/go/types) · [67 Go unsafe layout and size operations](https://pkg.go.dev/unsafe)

## ERR · Errors and assertions

A checked error must lead to the right action. Tests should demonstrate what callers observe after failure.

### ERR-01 · Returned errors

**Required · Partial** — Every operation returning an error

Handle each returned error, including those from writes, flushes, closes and deferred calls. Document the contract behind any intentional discard. Obtain a deviation for an unhandled error and record a false positive for a diagnostic on a proven infallible call.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — Ignoring a final write error can turn a partial file into a reported success.

**Example** — Return a flush failure even after a successful write.

**Pitfall** — A deferred Close silently drops a write failure.

**Evidence** — errcheck · blank checks enabled · B03, B04, B34

**Limits** — The checker can detect an unused result even when an API guarantees success.

### ERR-02 · Assertions

**Required · Partial** — Type assertions and map lookups

Use a two-result type assertion or a type switch. Check the result before relying on it. Distinguish a missing key from a legitimate zero value when presence matters.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — A single-result assertion panics if the dynamic type differs, while a missing map key returns a zero value.

**Example** — Check the boolean result before using a value as a string.

**Pitfall** — A type assertion assumes every decoded value is a string.

**Evidence** — errcheck · assertion checks · review · B03, B04, B07, B34

**Limits** — Even a successful assertion to a pointer type can produce a nil pointer.

### ERR-03 · Propagation

**Required · Partial** — Functions returning results and errors

Return the intended error as the last result. Do not return success after detecting failure. Specify valid partial results and committed effects. When confirmation can be lost, distinguish unknown completion from rejection and give callers a way to reconcile. Avoid logging the same incident at every layer. Expose the correlation identity and reconciliation deadline. Do not treat cancellation, timeout or loss of a reply as proof of rollback.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A nil error can authorize callers to consume a partial result.

**Example** — Propagate a parse error with the documented partial count.

**Pitfall** — A failed conversion returns zero and a nil error.

**Evidence** — nilerr · nilnesserr · revive/error-return · B03, B04, B34, B40

**Limits** — Analyzers can recognize some contradictory branches but cannot infer the intended contract.

### ERR-04 · Inspection

**Required · Partial** — Code classifying errors

Use errors.Is or errors.As to inspect wrapped causes. Match an error by identity only where a documented contract requires it. Never branch on a human-readable message.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Wrapper messages can change while the underlying cause stays the same.

**Example** — Use errors.Is to recognize a wrapped cancellation.

**Pitfall** — A caller searches a localized error message for a keyword.

**Evidence** — errorlint · govet/errorsas · B03, B04, B34

**Limits** — Some APIs specify exact sentinel identity. Document such a comparison.

### ERR-05 · Wrapping policy

**Required · Review** — API boundaries and error chains

Use the %w verb when callers are meant to see the underlying cause. Translate private implementation errors to stable public errors. Omit sensitive details from exposed messages.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Exposing a cause can make a storage implementation part of the public API.

**Example** — Translate a private storage miss to a domain error.

**Pitfall** — A public handler includes a raw database failure in its response.

**Evidence** — API review · error contract tests · B04, B34

**Limits** — Only the API owner can decide which causes are stable.

### ERR-06 · Typed nil

**Required · Partial** — Interfaces returned from success and failure paths

Return an explicit nil interface on success. A typed nil pointer stored in an interface can make it unequal to nil. Test both success and failure paths through the interface.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An interface retains the dynamic type of a nil pointer and can compare unequal to nil.

**Example** — Return nil explicitly when validation succeeds.

**Pitfall** — A function returns a nil error pointer through an error interface.

**Evidence** — staticcheck SA4023 · govet/nilness · tests · B03, B04, B34

**Limits** — Path-sensitive analysis may lose the dynamic type across a package boundary.

**A checked conversion with caller-visible context**

```go
func parseCount(s string) (uint64, error) {
	n, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("parse count: %w", err)
	}
	return n, nil
}
```

The caller can inspect the wrapped parse error. If parsing is an implementation detail, return a documented domain error instead.

Sources · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [16 Error trees, matching and joining](https://pkg.go.dev/errors) · [17 Working with errors and API contracts](https://go.dev/blog/go1.13-errors)

## NUM · Numeric correctness

Go permits narrowing conversions and defined integer overflow. Neither guarantees that a length, offset or control value remains meaningful.

### NUM-01 · Widths and units

**Required · Review** — Lengths, counters and serialized numbers

Use fixed widths and explicit byte order for wire formats and stored data. Use int for ordinary indexing after validation. Document units, scaling, rounding and invalid encodings.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Native integer width changes between targets and can change an encoded value.

**Example** — Read an unsigned 32-bit length in the documented byte order.

**Pitfall** — A file format stores a machine-sized integer using native layout.

**Evidence** — Review · cross-target vectors · B04, B09, B34

**Limits** — Test vectors must exercise each supported width.

### NUM-02 · Conversions

**Required · Partial** — Integer conversions that can change a value

Prove the source lies within the destination range before narrowing or changing signedness. Check the lower bound too. Perform validation before conversion, including conversion to int.

**Assessment** — Rule · package · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Integer conversion can truncate or reinterpret a sign without a runtime failure.

**Example** — Accept only values from zero through 65535 before converting a signed input to uint16.

**Pitfall** — A negative count becomes a large unsigned length.

**Evidence** — gosec G115 · boundary tests · B03, B04, B09, B34

**Limits** — Static range analysis may miss bounds checked in a helper.

### NUM-03 · Intermediate arithmetic

**Required · Review** — Size computations, offsets and counters

Before performing arithmetic that might overflow, check every intermediate result, including additions, subtractions, products and padding. Document deliberate modular arithmetic.

**Assessment** — Directive · package · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A wrapped product can pass a budget check after the damage is done.

**Example** — After checking for zero width, compare count with budget divided by width.

**Pitfall** — An allocation guard compares the already wrapped product with the limit.

**Evidence** — Review · boundary and fuzz tests · B04, B06, B34, B35

**Limits** — Include additions, padding and units in the proof.

### NUM-04 · Division and shifts

**Required · Partial** — Division, remainder and variable shifts

Check divisors. Handle the minimum signed integer divided by minus one if overflow matters. Validate variable shift counts against the intended field width and reject invalid negative counts.

**Assessment** — Rule · package · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Integer division by zero and negative runtime shift counts can panic.

**Example** — Check that a bit index is between zero and the field width minus one.

**Pitfall** — A caller controls the shift count without a range check.

**Evidence** — govet/shift · numeric tests · B03, B04, B34

**Limits** — An oversized shift may be legal Go and still lose the intended bit.

### NUM-05 · Floating point

**Required · Review** — Floating-point arithmetic, conversions and exact business quantities

Define rounding and comparison tolerances from the domain. Reject NaN and infinities where values must be finite. Check the range before converting to integers. Preserve exact integers in protocols. For conserved quantities, specify exact units, rounding stage and residual allocation. Verify conservation across splits, retries and reversals.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood unlikely, repair cost moderate.

**Rationale** — Comparisons with NaN can bypass a pair of ordinary range checks.

**Example** — Reject nonfinite input and test both representable endpoints.

**Pitfall** — A sensor validator rejects only values below or above two limits and accepts NaN.

**Evidence** — Review · nonfinite and endpoint tests · B04, B06, B34, B39, B40

**Limits** — Rounding can move a floating representation of an integer boundary.

### NUM-06 · Time arithmetic

**Required · Partial** — Durations, timestamps and elapsed time

Use time.Duration for intervals and time.Time for instants. Check bounds before scaling external numbers. Use elapsed time for timeouts and wall-clock timestamps for records. Specify the zone and treatment of skipped or repeated local times in calendar operations.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A value scaled twice can produce an unexpectedly long or negative timeout.

**Example** — Validate milliseconds once and convert them to a duration at the boundary.

**Pitfall** — An already scaled duration is multiplied by time.Second.

**Evidence** — durationcheck · review · clock tests · B03, B04, B34

**Limits** — Serialized times can lose monotonic clock information.

### NUM-07 · Explicit octal integers

**Required · Partial** — Integer literal tokens in handwritten Go sources

Use 0o or 0O for octal integer literals. Spell decimal zero as 0. Avoid any other multi-digit form beginning with zero unless the base is explicit.

**Assessment** — Rule · file · partial · baseline. Severity moderate, likelihood possible, repair cost low.

**Rationale** — An implicit base can change a reviewed permission mask or an apparently decimal count.

**Example** — Pass 0o640 as the permission mask and write the decimal count as 10.

**Pitfall** — Write 010 while intending ten or write 0_640 as a permission mask.

**Evidence** — gdcscheck · Inspect integer tokens. Match the leading zero followed by another octal digit or underscore. Verify the intended value before changing it. · B25, B34

**Limits** — Leave binary and hexadecimal integers, floats, imaginary literals, strings, rune escapes and test data alone. For generated code fix the generator where owned. Check inactive tags and generated cgo translations separately.

**Check the product before multiplication**

```go
func fits(count, width, budget uint64) bool {
	if width == 0 {
		return false
	}
	return count <= budget/width
}
```

The division guard is safe because width is checked first. The maximum is an allocation budget, independent of the machine integer limit.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [14 golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/) · [18 Gosec security analyzer](https://github.com/securego/gosec) · [55 Monotonic clocks](https://pkg.go.dev/time#hdr-Monotonic_Clocks)

## DAT · Strings, slices and maps

Copying a slice header, map value or interface can leave the underlying data shared. State whether a result is owned or borrowed.

### DAT-01 · Strings

**Required · Review** — String indexing, splitting and decoding

Use byte positions for bytes and rune iteration for code points. Validate UTF-8 when the protocol requires it. A rune count is insufficient for display width or user-perceived characters.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — UTF-8 code points may span several bytes and a visible character may span several code points.

**Example** — Validate text and split it only at the unit defined by the protocol.

**Pitfall** — A function truncates a user-visible name halfway through a multibyte encoding.

**Evidence** — Review · invalid and multibyte inputs · B04, B06, B34

**Limits** — Rune counts alone cannot predict terminal width.

### DAT-02 · Slice construction

**Required · Partial** — Slice allocation, append and variadic calls

Distinguish length from capacity. When building with append, begin at length zero unless existing elements are intentional. Preserve the returned slice. Pass variadic slices with ... when expansion is intended.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Appending to a pre-sized slice keeps its zero elements at the front.

**Example** — Allocate length zero with capacity n before appending n records.

**Pitfall** — Initialize length n and then append every record.

**Evidence** — makezero · gocritic/appendAssign · asasalint · B03, B04, B34

**Limits** — In the B03 calibration, asasalint reported a missed expansion for ...interface{} but missed the equivalent ...any declaration.

### DAT-03 · Aliasing

**Required · Review** — Shared buffers, slices, maps and nested objects

Copy data before retaining or modifying it beyond the owner’s contract. Check for aliasing through library calls, closures and nested values. Deep-copy shared state when necessary. Use a full slice expression to restrict append capacity only when sharing existing elements is intentional.

**Assessment** — Directive · package · judgment · baseline. Severity high, likelihood likely, repair cost moderate.

**Rationale** — A subslice can still point at the owner’s next message after the caller returns.

**Example** — Clone bytes before placing them on a queue for later use.

**Pitfall** — A worker retains a view into a reused read buffer.

**Evidence** — Review · mutate original after return · B04, B05, B34, B35

**Limits** — A shallow clone copies references to nested state.

### DAT-04 · Map semantics

**Required · Partial** — Map keys, updates, lookup and iteration

Initialize a map before writing. Check presence where zero is meaningful. Sort keys for deterministic output. Before lookup, insertion or deletion, establish that every key is hashable, including dynamic values nested in interface fields. Synchronize shared mutation.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Map writes require initialization, iteration order is unspecified and interface keys can panic during hashing.

**Example** — Initialize the map and sort its keys before deterministic serialization.

**Pitfall** — A serializer emits each map entry in range order and expects a stable digest.

**Evidence** — staticcheck SA5000 · govet/nilness · deterministic tests · B03, B04, B34

**Limits** — A nil-map check cannot rule out a panic from an unhashable dynamic key. Test a struct key with an interface field containing a slice.

### DAT-05 · Range semantics

**Required · Review** — Range loops and captured bindings

Account for copied range values. Modify slice elements by index where needed. For distinct loop variables, use declaration in the loop header under Go 1.22 or later language semantics. Assignment to an existing variable reuses that binding.

**Assessment** — Directive · package · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — The language version and declaration form affect whether a closure sees a distinct iteration variable.

**Example** — Pass a loop value as a goroutine argument when compatibility with older semantics is required.

**Pitfall** — An existing loop variable is captured and reassigned on every iteration.

**Evidence** — Review · capture and mutation tests · B04, B05, B34

**Limits** — A copied element can still refer to shared storage.

### DAT-06 · Nil, empty and indexed collections

**Required · Partial** — Optional collections, subslices and wire formats

Specify how nil and empty collections differ in memory and on the wire. Check bounds before indexing or slicing. Copy a small retained result when it would keep an unnecessarily large backing array alive.

**Assessment** — Rule · package · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Nil and empty collections can encode differently. Either has zero length, so even the first index is invalid. A short view can retain a large allocation.

**Example** — Check for an empty slice before using the last index and round-trip empty and absent fields separately.

**Pitfall** — A helper tries to read the last item at the index equal to the slice length.

**Evidence** — gocritic/offBy1 · round-trip, boundary and retention tests · B03, B04, B06, B20, B34

**Limits** — A check for an index equal to the length misses other invalid indexes and cannot establish retention or serialization behavior.

### DAT-07 · Equality at representation boundaries

**Required · Test** — Interface and generic comparisons, deduplication, cache keys, hashes and comparisons across representations

Define equality for the intended domain, including nil, NaN and signed zero where relevant. Establish that equality cannot panic on admitted dynamic operands, even within generic types or nested fields. Compare fields or use a canonical encoding consistent with the contract. Keep hashes consistent. Never infer value equality from padding, addresses or incidental storage.

**Assessment** — Rule · package · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Signed zeros can compare equal with different bit patterns. Representation-dependent keys can produce inconsistent lookup results.

**Example** — A key normalizes signed zero before hashing and rejects NaN under its documented policy.

**Pitfall** — A cache compares native struct bytes and accidentally includes pointer addresses and padding.

**Evidence** — Test equal values with different representations, differing significant fields, and applicable signed-zero, NaN, nil and empty policies. · B27, B34, B35

**Limits** — Byte identity is valid for byte protocols. Pointer identity may be deliberate. Use the applicable cryptographic verification or constant-time primitive for secrets under SEC-03.

**Returning an owned slice**

```go
func prefix(src []byte, n int) ([]byte, error) {
	if n < 0 || n > len(src) {
		return nil, ErrLength
	}
	return slices.Clone(src[:n]), nil
}
```

For bytes, slices.Clone separates subsequent mutations. For slices of pointers the copy remains shallow.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [19 Slice operations and shallow copies](https://pkg.go.dev/slices) · [33 Valid uses of unsafe.Pointer](https://pkg.go.dev/unsafe) · [47 Go language versions and loop variables](https://go.dev/blog/loopvar-preview) · [73 Constant-time comparisons](https://pkg.go.dev/crypto/subtle)

## RES · I/O and resource ownership

Each acquisition creates an obligation. Name the owner and define how partial success, cancellation and cleanup failures are reported.

### RES-01 · Acquisition

**Required · Partial** — Files, responses, locks and other acquired resources

Check the acquisition error before ordinary use or deferring cleanup. Follow the API contract for partial success. Release acquired resources on every subsequent exit unless ownership transfers. Never depend on collection, cleanup callbacks or finalizers to return capacity, close a resource on time or discharge a business obligation.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — An unsuccessful acquisition may leave nothing safe to close.

**Example** — Check the open error before scheduling a close.

**Pitfall** — A caller defers a method call on an invalid handle before inspecting the error.

**Evidence** — staticcheck SA5001 · bodyclose · review · B03, B04, B34, B37

**Limits** — Some APIs return a usable partial result with an error. Check the contract.

### RES-02 · Deferred calls

**Required · Partial** — Deferred cleanup in functions and loops

Defer cleanup in a scope short enough for the resource budget. Avoid accumulating deferred calls in a long loop. Arguments are evaluated when the defer is registered. Closures may observe later values.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Deferred calls run when the surrounding function returns, so a large loop can exhaust file descriptors.

**Example** — Use a per-item helper that defers its own close.

**Pitfall** — One outer function defers a close for every file in an unbounded directory.

**Evidence** — revive/defer · govet/defers · B03, B04, B34

**Limits** — Closures and direct deferred calls can capture different values.

### RES-03 · Finalization

**Required · Partial** — Flushing, closing and committing writes

Handle errors from buffered flush, close, commit and sync when applicable. Preserve the primary error and any material cleanup error. Specify the durability promised to callers.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A buffered operation can appear successful until finalization reaches the operating system.

**Example** — Join a material close error with an earlier copy error.

**Pitfall** — The client receives success before the buffered writer is flushed.

**Evidence** — errcheck · injected failures · B03, B04, B34

**Limits** — A successful close does not by itself establish durability.

### RES-04 · Short I/O

**Required · Review** — Readers, writers and stream framing

Process the bytes returned by a reader before handling its simultaneous error. Use io.ReadFull for fixed-size fields. Detect short writes and stop retries that make no progress.

**Assessment** — Directive · system · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A reader may return valid bytes together with an error.

**Example** — Process all bytes returned and then handle the reported error.

**Pitfall** — A loop discards the last bytes because the same read returned EOF.

**Evidence** — Review · short-reader and writer tests · B04, B06, B34, B35

**Limits** — A fixed-size header and a stream require different handling.

### RES-05 · Database lifetime

**Required · Partial** — Queries, statements, transactions and connection pools

Specify expected result sets and validity of partial output. Close statements and rows on all exits, cover additional result sets and check Rows.Err after iteration. Handle material close failures under RES-03. Commit or roll back according to the transaction contract. Route participating operations through the same transaction, including helpers. Verify the effective isolation, expected row identities or counts and constraints under competing writers. Discard provisional results on abort. Retry the entire decision only after a known retryable abort. Isolate pooled session state between principals.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An abandoned cursor can retain a connection and stall unrelated work.

**Example** — Close rows on early exit and inspect the iteration error.

**Pitfall** — A transaction writes through a separate pool connection by mistake.

**Evidence** — sqlclosecheck · rowserrcheck · review · B03, B04, B34, B39

**Limits** — Exhausting one set can leave another pending. Test early exit and an error after a valid row. Review cleanup even when a linter reports a redundant close.

### RES-06 · Resource budgets

**Required · Review** — Input-driven resource use

Bound open handles, buffered bytes, retries and queue lengths. Define behavior at saturation. Keep untrusted sizes out of unbounded ReadAll calls and allocations.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Per-request allocations add up across concurrent clients and retries.

**Example** — Limit queue capacity and reject excess work through a documented response.

**Pitfall** — A handler reads an unrestricted body into memory before checking its size.

**Evidence** — Review · saturation and leak tests · B05, B06, B19, B34

**Limits** — Choose budgets from actual deployment limits and expected concurrency.

### RES-07 · Opened object and access mode

**Required · Test** — Files or streams where permitted operations depend on object type, identity or open mode

Specify the allowed object classes and operations. Prevent unsafe blocking, device effects or truncation before opening untrusted objects. Establish the actual handle's identity, class and access mode from trusted acquisition and handle checks before use. Grant only the operations needed. Refuse an unprovable contract.

**Assessment** — Rule · system · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A path can be replaced between inspection and open. A read-only file can still satisfy a writer interface.

**Example** — A trusted storage broker creates a fresh private regular file exclusively and exposes only a reader after publication.

**Pitfall** — An importer checks a pathname, opens it with truncation and checks its type after damage may have occurred.

**Evidence** — Review the platform open protocol and test regular files, read-only handles, a pipe and a substituted entry in isolation. Check absence of unintended modification. · B28, B34

**Limits** — Root confinement, a preliminary Stat and interface narrowing alone are insufficient. Handle Stat cannot generally establish access flags. Use target guarantees or refuse unsupported storage.

### RES-08 · Coordinated file access

**Required · Test** — Multiple handles, aliases or buffered views with overlapping read, write, truncate or replacement activity

Assign one publishing owner or synchronize every participant. Define object identity, offsets, visibility, persistence and invalidation of stale readers. Check flush, close and required synchronization errors before reporting success. For crash durability, specify the storage contract, replacement sequence and recovery of interrupted publication. For recovery from a previous generation, compare the restored frontier with acknowledged effects before enabling writes. Make repair repeatable.

**Assessment** — Rule · system · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Independent buffers retain pending or prefetched data even when the individual Go methods are safe for concurrent use.

**Example** — One writer flushes and checks finalization before transferring a versioned object to readers, who open a fresh view.

**Pitfall** — Two buffered handles append to an alias without a coordination protocol and the reader reuses stale buffered input.

**Evidence** — Test interleavings through two names or descriptors, pending buffers, short writes and failed finalization. Verify exact published bytes. · B28, B34, B40

**Limits** — Read-only sharing and proven independent ranges need no global lock. Flush alone offers no crash durability. Respect each target filesystem's replacement contract.

**Preserving write and close failures**

```go
func copyAndClose(dst io.WriteCloser, src io.Reader) (err error) {
	defer func() {
		err = errors.Join(err, dst.Close())
	}()
	_, err = io.Copy(dst, src)
	return err
}
```

This helper takes ownership of dst. Named return values let deferred cleanup contribute its error while the return remains explicit.

Sources · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [16 Error trees, matching and joining](https://pkg.go.dev/errors) · [20 Reader and writer contracts](https://pkg.go.dev/io) · [21 Database connections, rows and transactions](https://pkg.go.dev/database/sql) · [46 Traversal-resistant filesystem APIs](https://go.dev/blog/osroot) · [64 Go filesystem handles and Root](https://pkg.go.dev/os) · [72 Go buffered I/O](https://pkg.go.dev/bufio)

## CON · Concurrency and synchronization

Document ownership and the event that makes a write visible to another goroutine. Timing and typical scheduling are insufficient.

### CON-01 · Data races

**Mandatory · Test** — Mutable data accessed from multiple goroutines

Prevent conflicting unsynchronized access to shared memory. Name the owner and lifetime of each shared invariant. Identify the happens-before relation that publishes each coherent state, including referenced objects. Use ownership transfer, locks, channels or appropriate atomics. Investigate every observed race. For each shared decision, specify its consistency contract, the transition that makes it effective and the outcomes concurrent observers may see. Race freedom alone cannot establish that contract.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — An unsynchronized read and write to the same location can violate the memory model.

**Example** — Publish an immutable snapshot through a synchronized handoff.

**Pitfall** — A writer mutates a map while readers traverse it without synchronization.

**Evidence** — Race tests · synchronization review · B05, B34, B36

**Limits** — The race detector sees only accesses and schedules reached during the run.

### CON-02 · Locks

**Required · Partial** — Locks, wait groups and structs containing them

Do not copy a used mutex, wait group or containing object. Keep the critical section small, define lock order and avoid blocking I/O or callbacks under a lock unless proven safe. Match every successful lock acquisition with exactly one corresponding release on all paths. A failed try creates no release obligation. Transfer responsibility only by an explicit synchronized handoff with a defined cancellation outcome. Forbid recursive acquisition of non-reentrant locks, including recursive read locking, and in-place lock upgrades or downgrades. Check indirect calls and waits for cycles. A failed try grants no access to protected state. Justify fallback freshness and authority independently.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — Copying a used lock creates separate synchronization state for the same data. A release can be lost between two goroutines or duplicated when cancellation races with a handoff.

**Example** — The sender releases on a cancelled unaccepted transfer. After an accepted transfer only the receiver releases.

**Pitfall** — Both parties defer Unlock, or a nested reader attempts RLock while a writer waits.

**Evidence** — govet/copylocks · revive · gocritic · Audit acquisition and release paths, helper calls and cancellation. Exercise failed try, successful transfer and abandoned transfer · B03, B05, B29, B34, B36

**Limits** — A copy warning cannot establish a consistent global lock order. Go permits a different goroutine to unlock. Existing copy diagnostics give no proof of release accounting. The Go runtime and custom lockers may have distinct contracts.

### CON-03 · Task accounting

**Required · Partial** — All goroutines, including background and process-lifetime tasks

Specify each task’s owner, start condition, stop path, completion signal, panic policy and resource lifetime. Register the first task before a wait can see an empty group. With explicit accounting, call Add before launch and pair every task with Done. Functions passed to WaitGroup.Go must never panic.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — A wait can finish too early if the first task registers itself after launch.

**Example** — Add the work before launch and defer Done at the start of the worker.

**Pitfall** — An initially empty group is incremented inside its first goroutine.

**Evidence** — govet/waitgroup · staticcheck SA2000 · B03, B05, B34

**Limits** — Cancellation requests a stop. Observe completion or a synchronized ownership transfer before releasing resources.

### CON-04 · Channel lifetime

**Required · Review** — Channel ownership and shutdown

Give any channel that needs closure a single closing authority. Close only after all sends have ended. Distinguish a closed channel from a zero value when needed. Document the use of nil channels to disable select cases.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — Sending on a closed channel panics and a closed receive can yield a zero value.

**Example** — A coordinator closes the result channel after joining all senders.

**Pitfall** — Two senders each close the same channel when finished.

**Evidence** — Review · close and shutdown tests · B05, B34

**Limits** — Some channels can be left open when no receiver requires an end signal.

### CON-05 · Atomics

**Required · Review** — Shared counters, flags and snapshots

Use typed atomics only for a documented invariant. Never mix atomic and ordinary accesses to a shared location. Use a lock for coupled fields unless a stronger argument is reviewed. Review lock-free publication for consistency, progress and safe reclamation. Protect check and effect as one decision. On contention revalidate the full predicate. Do not infer a coherent snapshot from individually safe operations or concurrent iteration.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — Several independent atomic loads cannot guarantee a consistent multi-field snapshot.

**Example** — Protect a balance and its revision with one lock.

**Pitfall** — A reader assumes two separate atomic loads describe the same update.

**Evidence** — Review · memory model argument · B05, B34, B36

**Limits** — Review ordering and publication of the data behind each pointer.

### CON-06 · Progress

**Required · Test** — Pools, permits, queues, blocking I/O, callbacks and joins

Bound parallelism. Include capacity limits and callbacks in wait dependencies. Specify acquisition order, how waits terminate and who releases each resource on failure. Test exhausted pools, blocked producers, slow consumers and cancellation while waiting. Prevent busy spinning, deadlock, leaks and starvation. Include database seats, callbacks and cross-process waits in the same dependency analysis. Preserve a bounded path for recovery.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — A large batch can exhaust resources even when every worker is race-free.

**Example** — Limit active workers and cancel pending sends during shutdown.

**Pitfall** — An incoming record starts a new goroutine with no bound or cancellation path.

**Evidence** — Timeout tests · repeated stress runs · B05, B34, B36, B41

**Limits** — Repeated stress tests can expose stalls but cannot prove progress.

### CON-07 · Condition predicates and shutdown

**Required · Test** — Protocols using sync.Cond

Associate each condition with a stable locker. Guard predicate reads and changes with that locker. Enter Wait holding it and recheck the predicate in a loop after every return. Publish state before notification, wake enough eligible waiters and ensure cancellation and terminal states cannot strand them. Join users before reclaiming shared state.

**Assessment** — Rule · system · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A notified waiter can lose the available item to another goroutine before it reacquires the lock.

**Example** — Wait while the queue is empty and open. On close change state under the lock and broadcast to all waiters.

**Pitfall** — Check once with if, then remove an element after waking even when another waiter consumed it.

**Evidence** — Exercise two waiters competing for one item, cancellation before and after registration, and shutdown with blocked users. Count consumers and join every waiter. · B29, B34

**Limits** — Go permits Signal and Broadcast outside the lock. Demonstrate that no notification is lost. Channels and other wait mechanisms retain their own contracts.

**Bound the batch and account for each task**

```go
func runBatch(jobs []Job, limit int) error {
	if limit <= 0 || len(jobs) > limit {
		return ErrBatchSize
	}
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func(j Job) {
			defer wg.Done()
			process(j)
		}(job)
	}
	wg.Wait()
	return nil
}
```

The owner chooses a fixed positive limit. Each job can be copied safely. The example assumes process always returns and owns its inputs. For blocking operations, pass a context, test cancellation and propagate failures.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [22 Data race detector](https://go.dev/doc/articles/race_detector) · [23 Go memory model](https://go.dev/ref/mem) · [54 Go atomic primitives](https://pkg.go.dev/sync/atomic) · [65 Deterministic concurrent tests](https://pkg.go.dev/testing/synctest)

## CTX · Cancellation and service lifetime

A goroutine needs an owner, an exit condition and an observable completion event. Passing a context only helps when blocking work observes it.

### CTX-01 · Context arguments

**Required · Partial** — Functions receiving deadlines or cancellation

Accept context.Context as the first ordinary parameter, conventionally named ctx. Never pass a nil context. Avoid storing request contexts on long-lived objects.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An explicit parameter makes the lifetime of a request visible at the call site.

**Example** — Pass ctx as the first ordinary parameter to Lookup.

**Pitfall** — A shared client stores one request context for later requests.

**Evidence** — revive/context-as-argument · staticcheck · B03, B05, B34

**Limits** — Framework callbacks may impose a signature. Adapt at their boundary.

### CTX-02 · Propagation

**Required · Partial** — Work started on behalf of a caller

Derive child work from the caller context. Use Background only at an ownership root. Treat cancellation detachment as a design decision with a separate deadline and owner.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Starting from an unrelated root can leave work running after the caller disconnects.

**Example** — Derive a shorter database timeout from the incoming request.

**Pitfall** — A request handler starts a query using a new background root.

**Evidence** — contextcheck · review · B03, B05, B34

**Limits** — Document ownership and a fresh deadline for intentionally detached work.

### CTX-03 · Cancel functions

**Required · Partial** — Derived contexts returning a cancellation function

Call the cancel function on every path when a derived operation ends, even if a deadline exists. Keep per-iteration lifetimes short. Make transfers of cancel ownership explicit.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — A parent can retain resources until cancellation or deadline expiry.

**Example** — Defer cancellation in the helper that owns one request.

**Pitfall** — An early return leaves a per-item timer alive until the end of the batch.

**Evidence** — govet/lostcancel · lifecycle tests · B03, B05, B34

**Limits** — Transfer of cancellation responsibility can be difficult to infer statically.

### CTX-04 · Context values

**Required · Partial** — Request metadata carried in a context

Use private comparable key types for request-scoped metadata. Pass ordinary options and dependencies explicitly. Do not grant authorization based on an unvalidated context value.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Common key types can collide across packages and obscure where data originated.

**Example** — Use a private key type and a typed accessor for a request identifier.

**Pitfall** — A string key is trusted as proof of administrator rights.

**Evidence** — revive/context-keys-type · review · B03, B06, B34

**Limits** — Key type checks cannot validate the provenance of a value.

### CTX-05 · Blocking operations

**Required · Review** — Blocking operations and timeout wrappers

For every blocking send, receive, wait or I/O call, identify how shutdown releases it. Pass cancellation to underlying APIs. Avoid abandoning work in a goroutine merely to implement a timeout. Distinguish cancellation from termination. When admission must stop, enforce a cutoff that holds even if another select case is ready. Join running callbacks before reclaiming their state.

**Assessment** — Directive · system · judgment · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — Returning from a timeout wrapper can leave the actual worker blocked.

**Example** — Use a cancellable send and guarantee the receiver’s lifetime.

**Pitfall** — A goroutine tries forever to return a result after its caller leaves.

**Evidence** — Review · forced-block tests · B05, B34, B35, B36

**Limits** — When several select cases are ready, cancellation has no guaranteed priority.

### CTX-06 · Shutdown

**Required · Test** — Long-lived services and owned background tasks

Define readiness, admission cutoff, maximum drain time and forced-stop policy. Stop accepting work, cancel or drain in the specified order, join workers and release owned resources. Reconcile accepted work, including long-lived connections and leased jobs. Test repeated shutdown, deadline expiry and startup failure. Before reopening after failover, establish writer authority and reconcile outstanding obligations or isolate them from new work.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Shutdown can race startup or strand a worker waiting on a released resource.

**Example** — Stop accepting work, drain or cancel requests, then join and close resources.

**Pitfall** — A service closes the shared connection while workers still use it.

**Evidence** — Integration tests · lifecycle review · B05, B34, B40, B41

**Limits** — Exercise partial startup and multiple shutdown requests.

**An interruptible send**

```go
func send(ctx context.Context, out chan<- int, n int) error {
	select {
	case out <- n:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

When both branches are ready, select may pick either one. This pattern does not guarantee that no value is delivered after cancellation.

Sources · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [23 Go memory model](https://go.dev/ref/mem) · [24 Context propagation and cancellation](https://pkg.go.dev/context) · [51 Go context guidance](https://go.dev/blog/context-and-structs)

## INP · Parsing and untrusted input

Validate structure and budgets before interpreting a payload. Keep the same rules at every boundary that handles the same message.

### INP-01 · Trust boundary

**Required · Review** — Input crossing a trust boundary

Document who controls each input, including configuration, filenames, environment values and messages. Validate type, range, syntax and cross-field invariants before use. Reject ambiguous representations. Define the authoritative decoding and normalization sequence. Authorize and consume the same identity. Reject collisions or downstream reinterpretation that could change a decision.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood likely, repair cost moderate.

**Rationale** — Configuration, filenames and headers can be controlled by different principals.

**Example** — Validate that a supplied range has an ordered start and end within the permitted interval.

**Pitfall** — An application trusts a file because its name ends in a recognized extension.

**Evidence** — Review · input contract · B06, B34, B38

**Limits** — A syntax check cannot establish ownership or permission.

### INP-02 · Length fields

**Required · Test** — Lengths, decompression, nesting and item counts

Bound encoded and decoded sizes before allocation. Check available bytes before slicing. Limit recursion, item counts and expansion. Define truncation and trailing-data errors. Distinguish genuine frame completion from a reader reaching its limit at a valid prefix.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A small representation can request a disproportionate amount of work or memory.

**Example** — Check header availability and cap the declared size before allocating.

**Pitfall** — A decoder reserves memory directly from an unbounded length field.

**Evidence** — Boundary tests · fuzzing · B04, B06, B14, B34

**Limits** — Test both the encoded and expanded size limits.

### INP-03 · Decoding policy

**Required · Review** — JSON and other structured external representations

Specify handling of unknown, duplicate and aliased fields, case, null, numbers, Unicode and reused destinations. Enforce duplicate policy separately. For a single JSON document, accept one complete value of the permitted shape and only allowed whitespace around it. Validate the whole bounded frame or require EOF on the next stream decode.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Two decoders can assign different meanings to repeated keys, approximated numbers or alternate spellings.

**Example** — Reject duplicate fields in a strict protocol and require EOF after a single document.

**Pitfall** — A service enables unknown-field rejection and assumes duplicate keys now fail.

**Evidence** — Decoder review · malformed suffix, second value, invalid shape and truncation tests · B06, B34, B35

**Limits** — Specify the exact decoder, version and options for differential tests.

### INP-04 · Wire representation

**Required · Review** — Durable binary formats, network frames and inter-process messages

Choose explicit field sizes, byte order, signedness, version and reserved-bit rules. Encode fields individually. Never serialize the in-memory layout of a Go struct by reinterpreting its address. For IPC, bound complete frames and outstanding requests. Bind replies to the request and peer generation. Specify truncation, half-close, cancellation and restart behavior.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Padding and native byte order can make a memory image depend on its producer.

**Example** — Encode fixed-width fields in an explicit order and verify known bytes.

**Pitfall** — A protocol sends the raw storage occupied by a Go struct.

**Evidence** — Known-answer vectors · protocol review · B04, B09, B34, B40

**Limits** — A round trip on one machine can conceal a portability problem.

### INP-05 · File access

**Required · Partial** — Filesystem paths derived from external data

Constrain externally selected paths to an authorized root. Account for symlinks, races and platform restrictions. Use rooted filesystem operations where supported and verify confinement on each target.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A path component can change between a separate validation step and the open operation.

**Example** — Use a trusted os.Root and a path policy suitable for the target system.

**Pitfall** — A program treats a cleaned path prefix as proof of confinement.

**Evidence** — gosec · filesystem tests · review · B03, B06, B34

**Limits** — Check platform restrictions, mounts, device files and permissions separately.

### INP-06 · Failure behavior

**Required · Test** — Malformed or incomplete input

Define the atomic unit of input. Reject malformed data with a documented error, without panic or partial publication of that unit. For resumable batches, bind the checkpoint to input identity and committed progress. Account for each accepted and rejected record. Test empty, oversized, truncated, nested and unexpected inputs.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A partially applied message can violate an invariant even when the function reports an error.

**Example** — Parse and validate a candidate before publishing its state.

**Pitfall** — An invalid second field leaves the first field applied to a shared object.

**Evidence** — Fuzz and regression tests · B06, B34, B35

**Limits** — Compare state before and after each negative case.

**Validate a two-byte length before slicing**

```go
if len(frame) < 2 {
	return ErrShortFrame
}
n := int(binary.BigEndian.Uint16(frame[:2]))
if n > maxPayload || n != len(frame)-2 {
	return ErrLength
}
return consume(frame[2:])
```

This example accepts exactly one frame. Its length field is unsigned and big-endian. No conversion of the input length to a narrower integer is needed.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [18 Gosec security analyzer](https://github.com/securego/gosec) · [19 Slice operations and shallow copies](https://pkg.go.dev/slices) · [20 Reader and writer contracts](https://pkg.go.dev/io) · [25 Go fuzzing](https://go.dev/doc/security/fuzz/) · [26 JSON decoder and interoperability](https://pkg.go.dev/encoding/json) · [46 Traversal-resistant filesystem APIs](https://go.dev/blog/osroot)

## SEC · Security and diagnostics

Protect the operation at its boundary. Treat logs, error messages, test fixtures and build output as potential disclosure paths.

### SEC-01 · Authorization

**Mandatory · Review** — Protected actions on objects or tenants

Validate identity and permission for each protected operation and resource. Deny access when required evidence is missing. Test cross-tenant access and privilege changes where applicable. Enforce the declared revocation bound at disclosure or commit. A cache hit or local endpoint alone cannot establish current authority.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A valid identity alone says little about access to a particular resource.

**Example** — Check the authenticated principal against the requested tenant and object.

**Pitfall** — A user may fetch any record by changing an identifier.

**Evidence** — Access-control review · negative tests · B06, B15, B34, B40, B41

**Limits** — Exercise both allowed and denied operations after permission changes.

### SEC-02 · Secrets

**Mandatory · Partial** — Credentials and confidential material

Keep live secrets out of source, examples, command lines, logs, panic reports and test artifacts. Use an approved secret source and define replacement and revocation procedures.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Logs, command lines and build artifacts can outlive a credential rotation.

**Example** — Retrieve a secret from a controlled provider and record only its reference.

**Pitfall** — A diagnostic dumps an authorization header.

**Evidence** — gosec G101 · review · secret scanning · B03, B06, B34

**Limits** — Pattern scanning can miss transformed values and flag harmless examples.

### SEC-03 · Cryptography

**Required · Partial** — Random values, cryptographic operations and negotiation

Use maintained cryptographic libraries and approved protocols. Use crypto/rand for unpredictable values. Specify key rotation, nonce uniqueness where required and retirement of algorithms. Reject insecure fallback options.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — An implementation can use a sound primitive with an unsafe nonce or fallback policy.

**Example** — Generate a secret token using crypto/rand and enforce the approved protocol.

**Pitfall** — A token generator relies on a predictable simulation source.

**Evidence** — gosec · security review · B03, B06, B34

**Limits** — Algorithm checks cannot prove key lifecycle or nonce uniqueness.

### SEC-04 · Interpreters

**Required · Partial** — SQL, process arguments, templates and other interpreters

Bind SQL values as parameters. Select identifiers from an allowlist. Pass separate arguments to a fixed executable and validate option handling, environment and working directory. Track stored and transformed data to each interpreter. Separate data from grammar at every layer. Constrain dynamic syntax to approved choices and validate semantic options such as URL schemes. Encode for the final context. Review every escape bypass and trusted-content conversion.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A value in one language can become an instruction in another.

**Example** — Bind SQL values and map permitted sort options to fixed identifiers.

**Pitfall** — A query includes raw input where an SQL identifier is expected.

**Evidence** — gosec · query and command review · B03, B06, B34, B38, B39

**Limits** — Parameter binding cannot replace authorization or option validation.

### SEC-05 · Diagnostics

**Required · Partial** — Logs, traces, metrics, diagnostic exports and public errors

Use structured events with stable field names and bounded, redacted data. Sanitize untrusted text for the destination. Keep public errors useful while limiting internal detail. Avoid duplicate logging. Preserve event boundaries across downstream rendering and export. Prevent untrusted fields from forging records or becoming executable spreadsheet cells.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood likely, repair cost moderate.

**Rationale** — Unchecked diagnostic fields can reveal private details or exhaust logging capacity.

**Example** — Record a bounded event code and a redacted request identifier.

**Pitfall** — A handler logs the full input and sends the raw internal error to the client.

**Evidence** — govet/slog · forbidigo · review · B03, B06, B34, B38

**Limits** — Structured logging cannot determine what a domain considers sensitive.

### SEC-06 · Source integrity

**Required · Partial** — Source text, comments and review artifacts

Reject misleading bidirectional controls in code. Review visually confusable identifiers and deceptive comments. Represent intentional test sequences with explicit escapes or isolated fixtures.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Some Unicode controls change display order and can obscure the source text seen by the compiler.

**Example** — Keep a deliberate Unicode control in an isolated escaped fixture.

**Pitfall** — A comment uses an invisible directional override that changes how a line appears.

**Evidence** — bidichk · gosec G116 · source review · B03, B07, B34

**Limits** — Bidirectional control checks cannot identify every confusable name.

### SEC-07 · Credential lifecycle

**Required · Review** — Components authenticating users, directly or through a provider

Inventory sign-in, enrollment and recovery paths. Apply the approved assurance level to each, throttle repeated attempts and revoke compromised credentials. Document factor, password storage and recovery policies, including delegated identity providers.

**Assessment** — Directive · system · judgment · service. Severity high, likelihood possible, repair cost high.

**Rationale** — A weaker recovery route can undermine the primary sign-in checks.

**Example** — Require equivalent identity proof for replacement factors and record the provider decision.

**Pitfall** — Reset a second factor on receipt of an unverified address.

**Evidence** — Identity flow inventory · provider settings · recovery and abuse tests · B15, B34

**Limits** — Local identity fixtures cannot validate provider settings or an actual recovery process.

### SEC-08 · Session and token validity

**Mandatory · Test** — Components accepting session identifiers, tokens or federated assertions

Validate credentials at the service boundary using trusted keys or server state. Enforce intended issuer, recipient, purpose, lifetime and applicable replay constraints. Rotate session identifiers on elevation. Test expiry, logout and revocation, including the documented propagation delay.

**Assessment** — Rule · workload · empirical · service. Severity high, likelihood possible, repair cost high.

**Rationale** — An intact credential may belong to another service or outlive a grant.

**Example** — Reject a correctly signed token addressed to a different recipient.

**Pitfall** — Trust a decoded claim without validating the credential.

**Evidence** — Validation policy · token rejection and session transition tests · B15, B34

**Limits** — Synthetic session state covers selected decisions only. Check provider metadata, keys and protocol bindings separately.

### SEC-09 · Object and field authorization

**Mandatory · Test** — Protected API operations including batch, export and background execution

Define permitted actions, objects and fields for each role and tenant. Enforce the policy at the authority before disclosure or mutation. Specify revocation timing and reject stale authority beyond that bound. Test denied reads and writes, changed grants, stale caches and cross-tenant identifiers. Verify denial leaves protected state unchanged.

**Assessment** — Rule · workload · empirical · service. Severity high, likelihood possible, repair cost high.

**Rationale** — A permitted object update can still change a privileged field through a shared Go struct.

**Example** — Decode a dedicated update type and authorize its fields against the loaded tenant record.

**Pitfall** — Decode request JSON directly into the stored account, including its role.

**Evidence** — Access matrix · response and state assertions · B15, B34

**Limits** — The cases must cover alternate paths, persistence queries and caches in the adopting service.

### SEC-10 · Business transitions

**Required · Test** — Ordered workflows, durable mutations, replayable effects and allocation of scarce resources, including offline work

Define transitions, actors, quantity limits, isolation and the commit point. Enforce invariants there. Specify what each acknowledgment promises. Bind replay to tenant, operation and payload. Define the replay horizon, conflict handling and recovery of uncertain outcomes. Test duplicate, concurrent, reordered and interrupted operations. Reject displaced writers at the effect destination. Bind durable intent to authoritative changes. Reconcile remote effects before unsafe replay. Treat compensation as a separate authorized, replay-protected operation.

**Assessment** — Rule · workload · empirical · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Individually valid requests can jointly overspend a balance or bypass a prerequisite.

**Example** — Atomically check and reserve stock using the transaction identifier as a deduplication key.

**Pitfall** — Check stock and decrement it in separate uncoordinated operations.

**Evidence** — Transition histories · committed state, replay after restart and reconciliation of external effects · B14, B34, B35, B39, B40, B41

**Limits** — In-memory transitions cannot establish database isolation or distributed rollback behavior.

### SEC-11 · Sensitive data handling

**Required · Review** — Components handling confidential or personal data, including offline processing

Classify sensitive data, document allowed destinations and set retention and deletion rules. Verify protection in transit, at rest, in backups and in client and server caches. Restrict access to encryption keys and test key rotation.

**Assessment** — Directive · system · judgment · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A protected database offers little assurance if URLs, caches or exports disclose the same data.

**Example** — Restrict access to exports, set their expiration and verify deletion after the retention period.

**Pitfall** — Send a reset code to a third-party analytics collector.

**Evidence** — Data flow inventory · storage and cache checks · rotation record · B14, B34

**Limits** — Handler responses reveal only a subset of downstream copies.

### SEC-12 · Security failures and alerts

**Required · Test** — Components making security decisions or responsible for their audit trail

List events requiring investigation. Record authentication decisions, authorization denials and security control failures with safe correlation data. Protect the audit trail, test alert delivery and deny protected effects when a required security decision fails.

**Assessment** — Rule · workload · empirical · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A missing decision can silently grant access and leave responders without a usable trace.

**Example** — Return a generic failure on a policy timeout and send a redacted event to a restricted sink.

**Pitfall** — Allow an update after an authorization lookup fails.

**Evidence** — Event catalogue · failure injection · alert receipt and audit access review · B14, B15, B34

**Limits** — Recording an event in a fixture cannot demonstrate operational monitoring or retention.

### SEC-13 · Release of untrusted files

**Required · Test** — Components redistributing files obtained from untrusted sources

Quarantine the object until an approved malware scan accepts the immutable bytes to be served. Bind the result to the object digest or immutable version, scanner policy and validity window. Deny publication on missing, stale, indeterminate or mismatched evidence. Reassess transformed objects.

**Assessment** — Rule · system · empirical · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A verdict attached to a mutable filename can authorize a different object.

**Example** — Only the accepted immutable version becomes readable. A changed version stays private pending a new verdict.

**Pitfall** — An upload becomes available through a direct download URL while a background scan is pending.

**Evidence** — Check direct and cached delivery paths with accepted, expired, unavailable and substituted benign fixtures. Inspect quarantine access and result provenance. · B31, B34

**Limits** — Use a trusted local or approved scanning service with appropriate confidentiality controls. Test doubles cannot establish coverage of the deployed scanner.

### SEC-14 · Provider decisions and delegated consent

**Required · Test** — Identity providers, authorization servers and delegated consent stores, for the roles actually implemented

Allow only documented response types, modes and flows. Prohibit access tokens in front-channel authorization responses. Authenticate and bind logout requests to the session or require user confirmation. Check consent per grant against client, resources, privileges and duration. Prompt explicitly when client identity is uncertain or scope expands. Show the terms and support inspection, change and withdrawal. Enforce revocation within a declared bound.

**Assessment** — Rule · system · empirical · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A valid identity does not establish that a client may gain more privileges or end a different session.

**Example** — A grant limited to reading one resource cannot silently extend to a second. Withdrawal invalidates the grant at consumers within the documented delay.

**Pitfall** — A saved login automatically authorizes a wider grant or an unrelated request terminates the session.

**Evidence** — Exercise disallowed responses, unbound logout, new or uncertain clients, added scope, refusal, expiry and revocation at every consumer. · B31, B34

**Limits** — Authorization code is the preferred flow. Ordinary clients continue under SEC-08. External decisions need deployed behavior and consent interface review.

**A parameterized query**

```go
row := db.QueryRowContext(
	ctx,
	"SELECT name FROM device WHERE id = ?",
	id,
)
var name string
if err := row.Scan(&name); err != nil {
	return "", err
}
return name, nil
```

The placeholder syntax is driver-specific. Binding a value does not establish the caller’s authorization to read the record.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [18 Gosec security analyzer](https://github.com/securego/gosec) · [21 Database connections, rows and transactions](https://pkg.go.dev/database/sql) · [26 JSON decoder and interoperability](https://pkg.go.dev/encoding/json) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [28 OWASP Go Secure Coding Practices Guide](https://owasp.org/projects/go-secure-coding-practices-guide) · [29 Avoiding SQL injection risk](https://go.dev/doc/database/sql-injection) · [49 SEI CERT C Coding Standard](https://www.sei.cmu.edu/library/sei-cert-c-coding-standard-rules-for-developing-safe-reliable-and-secure-systems-2016-edition/) · [52 Go random source for cryptography](https://pkg.go.dev/crypto/rand) · [56 Go structured logging](https://pkg.go.dev/log/slog) · [61 OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release) · [68 OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html) · [69 OAuth 2.0 Security Best Current Practice](https://www.rfc-editor.org/rfc/rfc9700.html) · [70 OpenID Connect RP-Initiated Logout 1.0](https://openid.net/specs/openid-connect-rpinitiated-1_0.html)

## NET · Network and service boundaries

Apply these rules to clients, servers and adapters. Define limits for the real transport and workload before accepting a default.

### NET-01 · Time budgets

**Required · Partial** — Network clients, listeners and streaming calls

Set explicit connection and operation deadlines. Bound request headers, bodies and idle periods. Document alternative liveness controls for streaming sessions. Do not rely on an unbounded default client.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — An idle connection can occupy a worker indefinitely.

**Example** — Set a request budget and separate limits for headers and body reads.

**Pitfall** — A remote call relies on an unrestricted client and a context with no deadline.

**Evidence** — gosec · deadline and slow-peer tests · B03, B05, B34

**Limits** — Streaming needs explicit idle and shutdown policies.

### NET-02 · Peer identity

**Mandatory · Partial** — Peer authentication, sensitive transports and local IPC

Use authenticated encryption for sensitive network traffic. Verify the expected peer identity and trust chain. Never disable verification for convenience. Test rejection of invalid peers. For local IPC, verify endpoint control and peer authority before accepting messages or delegated handles. Limit transferred rights and close rejected resources.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Encryption without peer authentication can deliver data to an unintended recipient.

**Example** — Use a trusted root set and verify the intended server name.

**Pitfall** — A configuration disables certificate verification to silence a local test failure.

**Evidence** — gosec G402 · negative integration tests · B03, B06, B34, B40

**Limits** — Exercise the verification path with invalid identity and trust configurations.

### NET-03 · HTTP responses

**Required · Partial** — HTTP response handling

Close acquired HTTP response bodies. Evaluate the status code independently of the transport error. Bound reading and draining. Propagate cancellation through requests.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — The HTTP client can return a successful transport result for a failed operation.

**Example** — Check status, cap the read and handle body closure on every acquired response.

**Pitfall** — A client processes an HTTP error page as if it were a successful reply.

**Evidence** — bodyclose · govet/httpresponse · review · B03, B04, B34

**Limits** — Response body checks cannot classify application-specific status codes.

### NET-04 · Destination policy

**Required · Partial** — Externally influenced outbound destinations

Restrict destinations for user-controlled URLs. Check schemes, resolved addresses and ports at connection time. Reapply policy after redirects. Include proxies and local services in the threat model.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A redirect or later address resolution can change the actual destination.

**Example** — Apply the permitted destination policy to each connection and redirect.

**Pitfall** — A fetcher validates only the original URL text.

**Evidence** — gosec G704 · network design review and redirect tests · B03, B06, B34

**Limits** — A request flowing to an HTTP client can raise G704. Check actual destination validation, redirect behavior and proxy resolution independently.

### NET-05 · Retries

**Required · Test** — Replayed requests, retried work, deliveries and stream checkpoints

Retry only safe or idempotency-protected operations. Set a total time and attempt budget across queueing, connection setup, fan-out, hedged calls and library retries. Back off with jitter where appropriate and honor cancellation. Test ambiguous completion and count attempts at the receiver. Bind acknowledgment and restart checkpoints to completed obligations. Do not skip gaps in a required prefix. Bound poison-message handling and authorize replay from quarantine.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A missing response can follow a successful write.

**Example** — Retry a bounded operation with a stable idempotency key and observe cancellation.

**Pitfall** — A timed-out payment is submitted again as a new operation.

**Evidence** — Fault-injection tests · B05, B06, B34, B35, B40

**Limits** — Verify how the remote service actually handles duplicate keys.

### NET-06 · Exposure

**Required · Review** — Listeners and administrative endpoints

Bind listeners intentionally. Protect administrative, metrics and profiling endpoints. Disconnect slow clients within the documented budget. Define shutdown and backpressure behavior.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A diagnostic listener can expose sensitive runtime details beyond its intended audience.

**Example** — Bind administrative traffic to a restricted listener and check authorization.

**Pitfall** — A public server exposes its internal profiling paths.

**Evidence** — Exposure review · load tests · B06, B34

**Limits** — Verify the deployed routing and proxy configuration as well as the Go handler.

### NET-07 · Protocol and browser boundaries

**Required · Review** — HTTP services, browser endpoints and protocol upgrades

Inventory exposed routes, supported versions, intermediaries and protocols. Bind forwarded metadata to trusted hops. Define allowed origins, media types, methods and redirect targets. For browsers, review cookie scope, request forgery defenses, response headers and content isolation.

**Assessment** — Directive · system · judgment · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Different interpretations of the same message by a proxy, handler and browser can invalidate a local check.

**Example** — Have the trusted ingress replace client-supplied forwarding fields and check the deployed result.

**Pitfall** — Derive the trusted client address from an arbitrary incoming header.

**Evidence** — Route inventory · effective proxy and browser configuration · protocol tests · B14, B34

**Limits** — A recorder omits intermediary behavior, browser enforcement and production configuration.

### NET-08 · Service work limits

**Required · Test** — Remotely triggered work, uploads, outbound calls and workers promising continued service

Bound work before decoding or scheduling it. Limit encoded and expanded size, fan-out, concurrency and expensive operations per caller or tenant and globally. Exercise each limit, refusal cleanup and recovery. Measure queue delay and service to unrelated callers during overload. When continuity is promised, reserve capacity for critical work and recovery. Bound degraded duration and backlog age. Test minimum useful service during dependency loss and safe catch-up.

**Assessment** — Rule · workload · empirical · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A small request can trigger unbounded memory use, queue growth or downstream charges.

**Example** — Apply a bounded body reader, limit expansion and reserve worker capacity before processing.

**Pitfall** — Read the complete upload before checking its length.

**Evidence** — Capacity assumptions · quota and recovery tests · B14, B34, B41

**Limits** — A byte limit alone gives no guarantee about processing cost or fairness.

### NET-09 · Authenticated media processing

**Required · Test** — Components terminating WebRTC media security or handling its protected media streams

Use a maintained transport implementation. Apply the key policy to media credentials and restrict negotiation to approved DTLS suites and SRTP protection profiles. Authenticate packets before releasing payload to decoders or downstream consumers. Bound rejection work and preserve progress of unrelated valid streams after malformed input.

**Assessment** — Rule · system · empirical · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A service can negotiate a connection correctly and still release unverified media or disrupt unrelated users.

**Example** — A rejected packet never reaches the decoder and the following valid frame is processed normally.

**Pitfall** — The server decodes payload before confirming authenticity or stops all sessions after a bad frame.

**Evidence** — Check deployed credentials, negotiation records and protected-stream test vectors. Verify rejection leaves decoder state intact and valid streams continue within budget. · B31, B34

**Limits** — Signaling-only systems need a distinct applicability decision. Verify implementation and effective deployment configuration separately.

**Detecting a response that exceeds a limit**

```go
const limit = 1 << 20
data, err := io.ReadAll(io.LimitReader(body, limit+1))
if err != nil {
	return nil, err
}
if len(data) > limit {
	return nil, ErrTooLarge
}
return data, nil
```

Read one extra byte to distinguish a body exactly at the limit from a truncated oversized one. The caller still owns and closes body.

Sources · [20 Reader and writer contracts](https://pkg.go.dev/io) · [24 Context propagation and cancellation](https://pkg.go.dev/context) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [28 OWASP Go Secure Coding Practices Guide](https://owasp.org/projects/go-secure-coding-practices-guide) · [30 HTTP client and server contracts](https://pkg.go.dev/net/http) · [31 TLS configuration and verification](https://pkg.go.dev/crypto/tls) · [61 OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release)

## SYS · Restricted language and ABI boundaries

Keep operations that bypass ordinary Go guarantees in small, owned adapters. State the platform assumptions and test the boundary directly.

### SYS-01 · Unsafe imports

**Required · Partial** — Direct imports of unsafe in handwritten Go

Require a reviewed deviation before directly importing unsafe. Confine any approved use to a narrow adapter. Record the safe implementation considered and why it was inadequate. Review generated and target-specific code separately.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — Low-level access can invalidate assumptions made by ordinary typed code.

**Example** — Keep a reviewed adapter behind a typed API with a recorded approval.

**Pitfall** — An application package imports unsafe for a speculative optimization.

**Evidence** — depguard · import and approval review · B03, B07, B34

**Limits** — An import check cannot inspect every transitive dependency or generated file.

### SYS-02 · Pointer validity

**Mandatory · Partial** — Pointer conversion, cgo calls and retained memory

Follow the permitted unsafe.Pointer conversion patterns and cgo pointer rules. Never rely on an integer to retain a Go object. Prove alignment, bounds, liveness and any required pinning.

**Assessment** — Rule · system · partial · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — An integer derived from a pointer does not keep the pointed-to object alive.

**Example** — Keep an owning reference and demonstrate validity for the complete operation.

**Pitfall** — A program saves an integer address across an allocation and later reuses it as a pointer.

**Evidence** — govet/unsafeptr and cgocall · specialist review · B03, B07, B34

**Limits** — Specialist review must cover the permitted conversion pattern and foreign retention.

### SYS-03 · Foreign interfaces

**Required · Review** — Assembly, cgo, dynamic loading, callbacks and linking directives

Review cgo, assembly, dynamic loading, compiler or linker overrides and callbacks at their boundaries. Document the ABI, ownership, allocator pairing, thread affinity, error transport and cancellation contract. Reject undocumented links to private runtime symbols.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — Cross-language calls may follow different ownership, error and threading conventions.

**Example** — Record which runtime allocates, retains and frees each buffer.

**Pitfall** — A callback retains borrowed memory after the owner releases it.

**Evidence** — ABI contract · specialist review · B07, B09, B22, B34

**Limits** — Inspect both sides of the boundary and the compiler settings.

### SYS-04 · Portability

**Required · Test** — Platform-specific layouts and foreign interfaces

Test supported widths, byte orders and target-specific definitions. Check structure sizes and offsets on both sides of an ABI. Include representative empty, unaligned and maximum buffers where the interface permits them.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — An ABI mismatch can corrupt values while the Go call site still type-checks.

**Example** — Compare field offsets on both sides using an independently compiled probe.

**Pitfall** — Only the size of a struct on the developer machine is tested.

**Evidence** — Target builds · ABI probes · B09, B34

**Limits** — Cross-compilation does not run the target ABI. Supply independently executed target probes when applicable.

### SYS-05 · Reflection

**Required · Review** — Reflective reads, conversion and dispatch

Prefer ordinary typed operations. When reflection is necessary, check validity, kind, assignability and access before use. Never let untrusted input choose arbitrary symbols or methods.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — Reflective operations can panic or expose capabilities otherwise excluded by a typed interface.

**Example** — Validate kind and assignability, then dispatch through an allowlist.

**Pitfall** — A request chooses an arbitrary reflected method by name.

**Evidence** — Review · malformed type tests · B07, B34

**Limits** — An accessible method may still be inappropriate for an untrusted caller.

### SYS-06 · WebAssembly and browser code

**Required · Test** — Browser-hosted WebAssembly and callbacks

For browser builds, define who releases callbacks and buffers. Avoid blocking the event loop. Test cancellation, re-entry and disposal in the actual host. A native race job cannot exercise browser-only code. Validate dynamic keys and value shapes before handing untrusted data to JavaScript. Use a Map, a dictionary without inherited properties or fixed schema assignment. Reject unapproved paths, including nested writes. Verify that the bridge leaves unrelated objects and prototypes unchanged.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — A callback that blocks the host event loop can prevent its own completion. A safe Go map can acquire different property semantics in the host.

**Example** — The bridge constructs a Map for untrusted keys and disposes of callbacks when the view closes.

**Pitfall** — The bridge recursively merges arbitrary keys into a shared JavaScript options object.

**Evidence** — Host integration tests · Exercise known, unknown and nested keys in the supported browser and check unchanged host state · B09, B31, B34

**Limits** — A WebAssembly cross-build establishes compilation only. The consuming project must run host tests. Independent JavaScript outside the Go bridge still needs review.

### SYS-07 · Foreign text and bounded buffers

**Required · Test** — Adapters exchanging text, byte buffers or lengths across an ABI or another representation boundary

Specify encoding, length units, capacity, lifetime and termination in both directions. Reject embedded zero bytes before a terminator-only interface when they would truncate data. For counted data preserve all bytes. Check conversion, terminator space and readable bounds before access. Compare the complete contracted value.

**Assessment** — Rule · system · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A foreign consumer can act on a prefix while Go validates the full string.

**Example** — Pass an explicit checked byte count for binary data. Reject an interior zero before a terminated pathname call.

**Pitfall** — Validate the whole Go name and call a native function that sees only its prefix.

**Evidence** — Round-trip empty, exact-limit and interior-zero inputs through the real adapter. Reject an overlong count or missing required terminator without an unbounded read. · B27, B34

**Limits** — Embedded zeros are legal Go data. Bounded lengths do not establish the validity, ownership or pinning of a pointer. Retain SYS-02 and SYS-03.

### SYS-08 · Platform startup and interrupt routing

**Required · Test** — Targets where project code, a generator or a supplied startup component controls interrupt routing or enablement

Inventory applicable sources and reserved slots against the platform specification. Verify the final linked routing and reset state. Establish valid stacks, runtime prerequisites, handler state and a defined safe response before enabling each source. Test startup, unexpected delivery and recovery on an appropriate target.

**Assessment** — Directive · system · empirical · baseline. Severity high, likelihood unlikely, repair cost high.

**Rationale** — A correct source declaration cannot establish what the boot image actually installs.

**Example** — An owned startup component validates linked routes and keeps sources disabled until the platform-approved handlers are ready.

**Pitfall** — An early enable precedes initialization, or an unassigned active slot points to an undocumented destination.

**Evidence** — Compare image, link map and platform inventory by target revision. Exercise a safe simulated unexpected event and verify the required target behavior on a representative board. · B30, B34

**Limits** — Hosted applications without control of routing are outside scope. Do not assume a Go function is an interrupt handler. Target manuals and qualified platform review are essential.

**Boundary review record**

```text
Interface       ReadFrame
Input           Borrowed bytes, valid during the call
Output          Copy owned by the caller
Lifetime        No retained pointer or callback
Evidence        Native layout probe and boundary tests
```

For each adapter, record enough information for a reviewer to reproduce the lifetime and layout checks.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [05 Go command reference](https://pkg.go.dev/cmd/go) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [32 cgo and Go pointer rules](https://pkg.go.dev/cmd/cgo) · [33 Valid uses of unsafe.Pointer](https://pkg.go.dev/unsafe) · [34 Go and JavaScript interoperability](https://pkg.go.dev/syscall/js) · [53 Go reflection](https://pkg.go.dev/reflect) · [61 OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release)

## DEP · Modules and reproducible builds

Reproduce the release environment independently of an editor workspace. Check module changes with the same care as source changes.

### DEP-01 · Pinned tooling

**Mandatory · Direct** — Reference checks and formatter selection

Use approved Go, gofmt, goimports, golangci-lint, govulncheck and gdcscheck versions. Change pins through reviewed policy. Preserve the module language version. Apply the per-file formatter rule in Reference checks when an explicit build constraint requires newer Go.

**Assessment** — Rule · repository · decidable · baseline. Severity high, likelihood possible, repair cost low.

**Rationale** — A tool update can change diagnostics or output without an application change.

**Example** — Record the module language version and resolved tool versions in the same run.

**Pitfall** — A runner downloads an unreviewed toolchain while checking the project.

**Evidence** — gdcs check · version checks · B01, B08, B10, B34

**Limits** — Version strings alone cannot establish artifact provenance.

### DEP-02 · Module hygiene

**Required · Partial** — Module graph and checksums

Commit applicable go.mod and go.sum changes together. Require an empty tidy diff and successful module verification. Inspect replacements, exclusions, tool directives and the minimum Go version.

**Assessment** — Rule · repository · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A seemingly local replacement can change what downstream builds resolve.

**Example** — Review the module diff and verify downloaded modules in a clean checkout.

**Pitfall** — A release depends on an unexplained local replacement.

**Evidence** — go mod tidy -diff · go mod verify · B08, B34

**Limits** — Module verification cannot establish that the original dependency was trustworthy.

### DEP-03 · Workspaces

**Required · Review** — Multi-module repositories and workspaces

Choose whether go.work is a project artifact or local convenience. Test each released module independently with GOWORK=off. Also test the integrated workspace when its combined behavior is shipped.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — An integrated workspace can conceal a missing dependency in a released module.

**Example** — Check every publishable module in isolation and test the combined workspace.

**Pitfall** — A library only builds inside a developer’s local workspace.

**Evidence** — Module jobs · workspace integration review · B08, B10, B34

**Limits** — Keep test results for both resolution modes when the workspace ships.

### DEP-04 · Dependency approval

**Required · Review** — Adding or updating dependencies

Review origin, license, maintenance, transitive costs and security history before adoption. Protect private paths through approved proxy and checksum settings. Do not disable integrity checks globally.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Transitive packages can alter licensing, maintenance and security obligations.

**Example** — Review the expanded graph and use configured access controls for private modules.

**Pitfall** — A build disables global checksum verification to resolve one private path.

**Evidence** — Dependency diff · provenance review · B08, B34

**Limits** — Review non-Go inputs such as C libraries and generators separately.

### DEP-05 · Known vulnerabilities

**Mandatory · Partial** — Every delivered build configuration

Investigate reachable findings in every shipped configuration. The supplied gate blocks reported vulnerabilities. Keep scan date and database provenance. Reflection and dynamic dispatch can limit analysis.

**Assessment** — Rule · repository · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A dependency can contain vulnerable functions that only some build variants reach.

**Example** — Record scan time, database identity, target and triage for each release variant.

**Pitfall** — A scanner timeout is treated as a clean report.

**Evidence** — govulncheck -test · triage · B08, B34

**Limits** — Call-graph analysis has limits around reflection and dynamic dispatch.

### DEP-06 · Build matrix

**Required · Test** — Published OS, architecture, tag and cgo combinations

Freeze the supported module, OS, architecture and feature level, compiler, cgo, tags, build mode, linker settings, generated inputs and runtime variants before assessment. Build each combination. Execute representative tests on the shipping configuration. Compare instrumented companions separately and retain evidence by purpose.

**Assessment** — Rule · repository · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Different build tags can select different implementations under the same package name.

**Example** — Retain a build record and target tests for each supported combination.

**Pitfall** — A cross-compiled binary is treated as proof of target runtime behavior.

**Evidence** — Target CI matrix · recorded results · B08, B09, B34

**Limits** — Representative tests need a documented relationship to actual deployment.

### DEP-07 · Privilege boundaries in automation

**Mandatory · Review** — Automated checks or builds accepting external inputs

Treat contribution code and event metadata as untrusted. Validate event fields before use. Isolate untrusted jobs and their outputs from privileged jobs, release credentials and writable shared state. Grant only the permissions needed for each job.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A test job executes contributor code with the permissions of its runner.

**Example** — Give pull request tests a read-only token and rebuild from a reviewed commit for release.

**Pitfall** — Expose a publishing credential to unreviewed tests.

**Evidence** — Event and permission matrix · runner and credential isolation review · B16, B34

**Limits** — Check runner settings and inherited secrets at the hosting provider.

### DEP-08 · Distribution inventory

**Required · Review** — Published packages, binaries, images and other release artifacts

Publish a versioned machine-readable component inventory covering each distributed target, including bundled and non-Go dependencies. Link it to artifact digests, document exclusions and record risk-based remediation deadlines with accountable owners.

**Assessment** — Directive · repository · judgment · distribution. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A module graph can omit packaged tools, system libraries and embedded assets.

**Example** — Reconcile the final image contents with the SBOM and track updates by component.

**Pitfall** — Use a development module list as the complete inventory for every container.

**Evidence** — Target-specific SBOM · digest comparison · vulnerability disposition log · B16, B34

**Limits** — Artifact identity alone cannot establish dependency completeness.

### DEP-09 · Hosted release provenance

**Required · Review** — Releases distributed for downstream consumption

Build releases on an assessed hosted platform using a documented workflow. Provide verifiable platform-generated provenance for each artifact through an authenticated channel. Before promotion verify the signature, trusted builder, source revision, expected build process and artifact digest against independent expectations.

**Assessment** — Directive · repository · judgment · distribution. Severity high, likelihood unlikely, repair cost high.

**Rationale** — An authentic statement about another artifact or builder does not authenticate this release.

**Example** — Compare retrieved bytes with the signed subject and reject an unexpected workflow.

**Pitfall** — Accept an unsigned checksum supplied beside the download as the only proof of origin.

**Evidence** — Builder assessment · workflow revision · signed attestations and verification records · B16, B34

**Limits** — A local signature fixture cannot establish hosted builder controls or SLSA conformance.

### DEP-10 · Deployed service components

**Required · Review** — Deployed services, including private deployments and third-party runtime components

Maintain a versioned inventory of deployed components and their approved origins, versions, maintenance status, owners and release identities. Set risk-based deadlines for security fixes and routine updates. Track overdue items to resolution or an approved time-limited decision. Reconcile the inventory with each deployment.

**Assessment** — Directive · system · judgment · service. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A service may ship no public artifact and still depend on vulnerable runtime components.

**Example** — A private service reuses its build inventory and reconciles base image and runtime additions with the deployed revision.

**Pitfall** — The service inventories only go.mod while an untracked native dependency is installed at deployment.

**Evidence** — Compare deployed digests, embedded and native dependencies, update records and deadlines. Check overdue decisions against GOV-02. · B32, B34

**Limits** — Reuse DEP-08 evidence where both profiles apply. Keep private inventories access-controlled and preserve DEP-05 and Mandatory gates.

**Example target split**

```sh
gdcs check --module processor
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  gdcs check --cross --module viewer
```

The native job runs ordinary and race tests. The cross job checks and builds the selected target. A browser test runner is still needed for release.

Sources · [05 Go command reference](https://pkg.go.dev/cmd/go) · [11 Go documentation comments](https://go.dev/doc/comment) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [35 Go modules and workspaces](https://go.dev/ref/mod) · [36 Go toolchain selection](https://go.dev/doc/toolchain) · [37 govulncheck usage and limitations](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) · [48 Release history and patch versions](https://go.dev/doc/devel/release) · [61 OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release) · [62 OpenSSF project security baseline 2026.08.28](https://baseline.openssf.org/versions/2026-08-28) · [63 SLSA 1.2 build requirements](https://slsa.dev/spec/v1.2/build-requirements)

## TST · Verification and maintenance

Test the contract behind the rule. A test that compiles a package cannot establish that its timing, ownership or failure behavior is correct.

### TST-01 · Baseline

**Mandatory · Test** — Every change entering a protected branch

Require a successful build, applicable static checks and tests for every change. Preserve the first result and every retry. Separate confirmed failures from gaps such as tool crashes, skipped required jobs and wrong-target scans. Record both when they coexist. Block promotion until each is resolved.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A skipped job can produce the same absence of diagnostics as a successful run.

**Example** — Require named successful jobs for the exact revision and target.

**Pitfall** — A CI script ignores a failed analyzer invocation.

**Evidence** — CI logs · target inventory · B01, B10, B11, B34

**Limits** — A successful command with no selected packages needs investigation.

### TST-02 · Regression tests

**Required · Test** — Corrected defects

For each corrected defect, reproduce the failing behavior and preserve a regression test. Cover ordinary inputs, boundaries, errors, partial results and externally visible state after failure.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A small reproducer can distinguish a real fix from a change that merely hides a symptom.

**Example** — Capture the failing boundary case before correcting the parser.

**Pitfall** — Only a typical successful input is exercised after a truncation fix.

**Evidence** — Review · ordinary test suite · B04, B06, B34

**Limits** — A regression test must check observable behavior and residual state.

### TST-03 · Fuzzing

**Required · Test** — Decoders, parsers and externally controlled protocols

Fuzz untrusted parsers, decoders and protocol boundaries. Seed meaningful valid and invalid examples. Assert named invariants on accepted values and caller-visible state after rejection. Preserve the first failure and minimized cases as permanent regression inputs.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Seed cases cover familiar inputs while mutation explores combinations a reviewer can overlook.

**Example** — Assert a size invariant and round-trip property during fuzzing.

**Pitfall** — A parser fuzz target ignores the decoded result and checks only for a panic.

**Evidence** — Scheduled fuzz jobs · saved corpus · B06, B34, B35

**Limits** — A finite run gives no guarantee about unvisited inputs.

### TST-04 · Concurrency tests

**Required · Test** — Concurrent operations on supported native targets

Run race tests on supported native targets. Test simultaneous work, cancellation and shutdown under load. Use explicit synchronization in tests instead of timing guesses. Preserve failure reports. Force conflicting operations across each relevant boundary. Compare intermediate effects, receipts and final state to permitted histories. Exercise progress as well as refusal.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A data race and a deadlock arise through different failure mechanisms.

**Example** — Use synchronization to force overlapping calls and bound the shutdown wait.

**Pitfall** — A test sleeps for a guessed delay and assumes the worker has finished.

**Evidence** — go test -race · stress tests · B05, B34, B36, B39, B40, B41

**Limits** — A clean race run cannot prove absence of leaks or deadlocks.

### TST-05 · Maintainability

**Advisory · Review** — Design changes and measured hot paths

Split code at changes in responsibility or ownership. Review exceptional nesting, duplication and hot allocations. Justify optimization with measurements. Keep thresholds tied to the actual workload.

**Assessment** — Directive · system · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A hard line-count target can encourage arbitrary splits that hide the actual invariant.

**Example** — Profile allocations before introducing a buffer pool.

**Pitfall** — Several helpers share hidden state solely to meet a complexity quota.

**Evidence** — Review · benchmarks and profiles · B10, B34

**Limits** — Measurements need a representative workload.

### TST-06 · Tool regression

**Required · Test** — Initial adoption and every tool or policy update

Run the profile fixtures before adoption and after a tool or policy change. Require clean controls to pass and each intentional defect to produce its expected diagnostic. Investigate new or missing findings before adjusting expectations.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An analyzer rename or default change can silently remove coverage.

**Example** — Compare both clean controls and expected diagnostics under each pin.

**Pitfall** — The team updates the expected output to accept a missing warning without investigation.

**Evidence** — gdcs test-profile · change review · B03, B11, B24, B34

**Limits** — A synthetic fixture establishes behavior for that case only.

**A focused fuzz run**

```sh
go test -run='^$' -fuzz='^FuzzDecode$' \
  -fuzztime=60s ./internal/decoder
```

Use a real package path and one matching fuzz target. Regular go test runs seed examples. Sustained mutation requires an explicit fuzz run.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [15 Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive) · [22 Data race detector](https://go.dev/doc/articles/race_detector) · [25 Go fuzzing](https://go.dev/doc/security/fuzz/) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [38 golangci-lint v2.16.0 release](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0)

## GOV · Deviations and change control

Distinguish a defect, an approved deviation and a tool limitation. Preserve the decision and the evidence behind it.

### GOV-01 · Mandatory rules

**Mandatory · Review** — Mandatory requirements and disputed findings

Never waive a Mandatory directive. When a tool misreports compliant code, obtain independent evidence of compliance and record a false positive before narrowly suppressing it. The underlying directive still applies.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A waiver cannot establish the safety property that a mandatory directive requires.

**Example** — Demonstrate compliance independently and record a false positive against the exact scope.

**Pitfall** — A release owner accepts an unresolved mandatory violation as residual risk.

**Evidence** — Reviewer sign-off · evidence record · B01, B11, B34

**Limits** — An independent reviewer must evaluate the evidence itself.

### GOV-02 · Required rules

**Mandatory · Review** — Deviations from required directives

Obtain independent approval before deviating from a Required directive. Record the ID, scope, revision, rationale, risk, alternatives, compensating measures, owner, approver and expiry or review trigger. Resolve expired decisions before release.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — If approval could itself be waived, an owner could authorize any departure alone. Independent review keeps each exception tied to a risk, a scope and a point for reconsideration.

**Example** — An independent approver records the adapter, risk, mitigation and expiry date.

**Pitfall** — A project inherits a broad exception with no named owner.

**Evidence** — Deviation register · independent approval tied to the reviewed revision and scope · B01, B11, B34

**Limits** — A valid register row cannot establish that a compensating control works.

### GOV-03 · Suppressions

**Required · Partial** — Suppressions and exclusions

Use a single named linter and the smallest relevant scope. Include the decision ID and explanation. Remove stale directives. Review tool-specific ignore directives, path exclusions and generated markers.

**Assessment** — Directive · repository · partial · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — An excessively broad suppression can conceal future unrelated regressions.

**Example** — Name one linter and link a current decision on the affected line.

**Pitfall** — A package-wide suppression disables every diagnostic without explanation.

**Evidence** — nolintlint · decision ID review · B03, B11, B34

**Limits** — A linter may accept an explanation without checking the approval record.

### GOV-04 · Integrity of checks

**Mandatory · Review** — Changes to CI, configuration, tools and required checks, and all claims of conformity

Protect configuration and CI changes through independent review. Isolate credentials. Never apply blanket suppressions, silently weaken a gate or count tool failure as success. Authenticate evidence and approvals under independent trust policy. Bind decisions to subject, full assessment context, attachment digests and validity period. Mark missing, stale, substituted or unverifiable proof incomplete. Separate external assessments.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — The same change could introduce a defect and weaken the check that would catch it. Two different names in a file cannot establish independence and a digest alone cannot identify the producer.

**Example** — A protected gate checks the reviewer account, approved runner and revision against its own policy and verifies the captured evidence bytes.

**Pitfall** — A project sets its own controlled flag and supplies two strings as proof of independent approval.

**Evidence** — Protected pipeline · change review · Protected review or signed records, immutable evidence snapshot and subject verification · B11, B32, B34

**Limits** — Inspect actual hosting rules and permission boundaries independently of repository files. A verifiable protected review record may suffice. A signature from an unapproved identity proves no authority. Evidence integrity cannot prove the substance of the review.

### GOV-05 · Findings and scope

**Required · Review** — Reconciliation of all release findings

Classify findings as corrected, approved deviation, documented false positive or unresolved. Track vendor, generated and platform-specific code separately. Justify selected and omitted profiles for every shipped variant. Activate duties by behavior across modules, native dependencies, deployments and external memory. Reconcile conflicts, evidence gaps and every blocking finding before release.

**Assessment** — Directive · repository · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A clean summary can omit targets, generated code or unresolved defects. Silently omitting a profile can remove every relevant check.

**Example** — A public service shipped in a container records both service and distribution evidence and explains its native allocator.

**Pitfall** — A service claims baseline only because it is built as a Go command.

**Evidence** — Release record · scope reconciliation · Profile decision table, deployment inventory and per-target assessment matrix · B10, B11, B12, B13, B23, B32, B34, B35

**Limits** — A count of diagnostics cannot establish coverage. Imports alone cannot establish deployment roles. Treat an unconfirmed role as incomplete and record the responsible assessor.

### GOV-06 · Policy evolution

**Advisory · Review** — Revisions to the standard and checks

Review rule precision and developer cost regularly. Promote a new check only with a documented rationale, positive and negative examples and a migration plan. Keep retired IDs reserved.

**Assessment** — Directive · repository · judgment · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Stable identifiers let teams revisit past decisions as the policy changes.

**Example** — Retain the retired ID and explain the replacement and migration.

**Pitfall** — An existing ID is reused for an unrelated policy.

**Evidence** — Policy diff · regression suite · B01, B10, B12, B34

**Limits** — A successful synthetic check says little about adoption cost on real projects.

### GOV-07 · Repository access

**Required · Review** — Authoritative repositories for open-source projects

Enforce multi-factor access to sensitive repository resources. Restrict new collaborators to explicitly assigned or minimum privileges. Prevent direct changes to the primary branch and require confirmation or stronger protection for deletion. Audit exceptions and access changes.

**Assessment** — Directive · repository · judgment · open-source. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Local review conventions alone cannot constrain changes made through the hosting service.

**Example** — Require pull requests and inspect which identities can bypass the policy.

**Pitfall** — Grant administrator access to every new collaborator.

**Evidence** — Hosting settings export · role review · branch protection and bypass list · B16, B34

**Limits** — A local Git clone omits server enforcement and identity settings.

### GOV-08 · Public maintenance record

**Required · Review** — Publicly maintained projects and their release channels

Use encrypted project channels and authenticate distribution endpoints. Publish canonical repositories with attributable history, reviewable source, dependency lists and open-source license terms. Include license files in releases. Document use, contribution, discussion, issue reporting and a security contact. Exclude generated executables and unreviewable binaries from source control.

**Assessment** — Directive · repository · judgment · open-source. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Users need to find authoritative source and know where to report a problem safely.

**Example** — Test the documented installation path and verify the private reporting route.

**Pitfall** — Publish only a binary archive and an unmonitored public issue tracker.

**Evidence** — Public repository index · contribution and disclosure guides · release contents · B16, B34

**Limits** — A file inventory cannot show that a security contact responds.

### GOV-09 · Product requirements and implementation

**Required · Review** — Every shipped target and its maintained product behavior, including safety, security, resource and failure obligations

Give each requirement and invariant an ID and owner. Map targets, assets, symbols and verification evidence in both directions at the assessed revision. Include every shipped component, generated input and external dependency. Resolve links for critical decisions, error paths and lifecycle transitions to executed tests or reviewed proof. Resolve orphaned behavior and stale links before release. For critical operations specify forbidden effects and minimum useful service per fault. Assign each degraded decision an authority, bound and recovery owner. Verify outcomes from independent observations, retaining failures and evidence gaps together.

**Assessment** — Directive · repository · judgment · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — Statement coverage cannot show that the intended failure policy exists or that a build variant implements it.

**Example** — REQ-17 links an overflow rejection to decoder.Read, its 32-bit variant and TestLimit. The reverse lookup identifies the owner and rejection invariant.

**Pitfall** — Only a package coverage percentage is attached to a critical shutdown change.

**Evidence** — Review the requirement-to-symbol-to-test graph and its reverse. Include deviations, change impact, target applicability and evidence digests. Check stale, missing and unowned edges. · B26, B34, B35, B41, B42

**Limits** — Use package-level groups for routine paths and a reviewed contract for vendor code. A complete graph cannot prove a requirement correct. Do not infer full path equivalence from a link.

**A narrowly scoped suppression**

```go
_ = f.Close() //nolint:errcheck // DEV-017 preserves the read error.
```

DEV-017 is illustrative. Assume a read-only resource and an approved decision showing that the close error has no material consequence. Preserve the read error. The reviewer must validate the decision independently.

Sources · [05 Go command reference](https://pkg.go.dev/cmd/go) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [11 Go documentation comments](https://go.dev/doc/comment) · [14 golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/) · [15 Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive) · [35 Go modules and workspaces](https://go.dev/ref/mod) · [39 MISRA compliance methodology](https://misra.org.uk/compliance/) · [40 golangci-lint command reference](https://golangci-lint.run/docs/configuration/cli/) · [61 OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release) · [62 OpenSSF project security baseline 2026.08.28](https://baseline.openssf.org/versions/2026-08-28) · [63 SLSA 1.2 build requirements](https://slsa.dev/spec/v1.2/build-requirements)

## MEM · Memory management and garbage collection

Account for the full cost of keeping data alive. Begin with bounded Go storage. Measure allocation rate, the live set, scannable memory and process costs separately before choosing a representation.

### MEM-01 · Allocation bounds

**Mandatory · Test** — Input-dependent sizes and capacity hints

Validate count, element width, overhead and aggregate concurrency before allocating or growing storage. Reject overflow and work above the admitted limit before conversion to int.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — A valid per-item length can still exhaust a process when multiplied by width or active requests.

**Example** — Reject a nonzero width when count exceeds the byte budget divided by width. Reserve capacity after admission.

**Pitfall** — Convert a wire count to int and multiply before validating it.

**Evidence** — Boundary tests at zero, limit, limit plus one and arithmetic extremes · B06, B17, B34

**Limits** — Allocator rounding and transient copies require headroom beyond the payload.

### MEM-02 · Ownership and borrowing

**Required · Review** — Borrowed slices, maps, strings and buffers

State who owns storage, what may mutate it and when each borrow ends. Copy or transfer ownership before retaining a borrow across reuse, cancellation or a goroutine boundary.

**Assessment** — Directive · system · judgment · baseline. Severity high, likelihood possible, repair cost high.

**Rationale** — A second owner can observe the next request or race with reuse even when the slice header is private.

**Example** — Clone a decoder view before queuing it for later work.

**Pitfall** — Return a scratch buffer while a worker still holds a subslice.

**Evidence** — API contracts and cancellation and race tests · B05, B19, B20, B34

**Limits** — A race detector cannot detect sequential misuse of stale bytes.

### MEM-03 · Backing store retention

**Required · Test** — Long-lived views or shrinking collections

Bound the backing storage reachable from retained results. Detach small views from oversized arrays or strings where their lifetime would exceed the retention budget. Clear obsolete pointers in owned slice tails.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — Even an empty view can keep the entire allocation reachable.

**Example** — Use strings.Clone for a small key outliving a large record and clear removed pointer slots.

**Pitfall** — Reslice to zero and keep the backing array indefinitely.

**Evidence** — Live heap after a burst and recovery with the same retained results · B20, B34

**Limits** — A full slice expression restricts append capacity but preserves the original backing store.

### MEM-04 · Allocation churn

**Advisory · Test** — Measured hot paths

Prefer an accurate bounded capacity or caller-owned destination when profiling shows allocation churn. Compare equal outputs and include the cost of clearing storage.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood likely, repair cost moderate.

**Rationale** — Repeated growth allocates replacement arrays and copies previously written data.

**Example** — Append to an admitted capacity estimate and compare bytes per operation.

**Pitfall** — Reserve the largest possible buffer for every small message.

**Evidence** — Allocation profile and paired benchmarks · B17, B34

**Limits** — Compiler escape decisions can change between releases.

### MEM-05 · Pointer density

**Advisory · Test** — Large live object graphs

Consider contiguous typed values, checked indexes and separating pointer-free payloads from metadata when scanning dominates. Preserve validity, bounds and identity.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Many individually allocated nodes may increase scannable memory and indirect loads.

**Example** — Measure indexed edges against linked nodes at the same cardinality.

**Pitfall** — Encode Go pointers as integers to hide them from the collector.

**Evidence** — Comparable traversal results, live bytes and scannable heap · B18, B34

**Limits** — Scannable bytes are a proxy for potential scan work. They do not count pointers.

### MEM-06 · Bounded reuse

**Advisory · Test** — Reusable temporary objects

Prefer local reuse before shared pooling. Limit retained capacity by size class and discard oversized buffers. Treat sync.Pool as an optional cache and tolerate arbitrary eviction.

**Assessment** — Rule · workload · empirical · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Reuse can reduce churn while increasing idle memory and contention.

**Example** — Reset a worker-owned scratch buffer and discard it above the retention cap.

**Pitfall** — Assume every item placed in a pool will be returned for cleanup.

**Evidence** — Burst and steady-state allocation and retention comparison · B19, B34

**Limits** — A pool provides neither a quota nor a guaranteed eviction schedule.

### MEM-07 · Reuse safety

**Required · Test** — Storage crossing tasks or trust boundaries

End all outstanding borrows before reuse. Reset logical state, clear obsolete references and erase sensitive bytes in owned storage before another principal can read them. Reject reuse when erasure cannot be assured.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood possible, repair cost moderate.

**Rationale** — Logical length alone does not erase the accessible backing array.

**Example** — Clear the full owned writable region before transfer and test two distinct tenants.

**Pitfall** — Clear only the current short slice after it previously held a longer token.

**Evidence** — Alternating-owner tests with sentinel bytes and the race detector · B15, B19, B34, B35

**Limits** — Clearing one buffer cannot erase copies made by other software.

### MEM-08 · Retention limits

**Required · Test** — Queues, caches, batchers and worker sets

Set both cardinality and byte bounds, including in-flight and pending work. Specify saturation, eviction and shutdown behaviour and test recovery after overload. Account for reachable backing storage, abandoned work and overlapping generations. Verify capacity recovery with an empty reuse cache. Do not assume collection by a deadline.

**Assessment** — Rule · workload · empirical · baseline. Severity high, likelihood likely, repair cost moderate.

**Rationale** — A queue bounded by item count can retain arbitrarily large objects.

**Example** — Reserve byte credits before enqueueing and return them on every exit.

**Pitfall** — Start another waiting goroutine on each full-queue event.

**Evidence** — Overload, cancellation and drain tests · B05, B20, B34, B37

**Limits** — Include shared backing storage in the accounting model.

### MEM-09 · Workload budgets

**Required · Test** — Memory-sensitive workloads

Before measurement, sign a workload plan with runner, hardware, load schedule, tolerances, byte ceilings, service objectives, population, phases, repetitions, validity and aggregation. Require at least ten distinct independent launches per workload and target on the approved controlled runner. Enforce every hard bound per applicable trial. Aggregate only declared statistical objectives. Reconcile all attempts, including failed and aborted launches. Justify invalidations and retain replacements.

**Assessment** — Rule · workload · empirical · memory-sensitive. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — A faster microbenchmark can hide worse tail latency or an unsustainable peak. A median can hide a broken hard service guarantee or an isolated collapse.

**Example** — A hard latency ceiling fails on one excessive trial even when the other nine pass. A separate median goal uses its declared statistic.

**Pitfall** — A p99 breach is discarded as an outlier after seeing the results.

**Evidence** — Versioned workload definitions, runner evidence and per-trial values · Authenticated run inventory, raw records, fixed thresholds and independently recomputed verdicts · B21, B23, B33, B34, B35

**Limits** — Budgets are specific to the stated workload and target. Ten trials are a floor for repeatability, not a guarantee of tail precision. Size each observation window for its claimed objective. Equal measurements can be genuine.

### MEM-10 · GC measurement

**Required · Test** — Memory-sensitive workloads

Observe uninterrupted startup, steady load, burst, recovery and drain through close. Separate forced-collection diagnostics. Capture phase boundaries, elapsed time, offered and completed work, failures, throughput and latency samples or histograms. Record allocation byte and object deltas, rates, live and scannable heap, GC CPU and cycles, process and container memory and peaks, runtime settings and sampling limits. Keep raw inputs with or without thresholds. Trace material regressions before acceptance. Exercise representative memory pressure under the declared CPU limit. Relate allocation assists, scan work and retention to tail latency and recovery. Record unavailable observations and their impact.

**Assessment** — Rule · workload · empirical · memory-sensitive. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — Total allocated bytes measure traffic while live bytes measure retained state. Forced collections perturb later phases and an operation count alone cannot justify a percentile.

**Example** — Record an uninterrupted service run and a separately labeled forced-GC experiment using equivalent inputs.

**Pitfall** — Treat forced collections between every phase as evidence of natural service latency.

**Evidence** — Runtime metrics, process counters, profiles and phase logs · Replay per-phase calculations and check peak intervals, operation counts and metric availability · B17, B18, B19, B20, B21, B33, B34, B35, B37

**Limits** — Sampling can miss short peaks. Record units, cadence and metric availability. Document platform equivalents. Report insufficient samples as inconclusive for the requested percentile. A cumulative high-water mark cannot establish recovery.

### MEM-11 · External adapters

**Mandatory · Partial** — External memory and native allocation

Confine external allocations to reviewed packages with an explicit owner and quota. Require a measured end-to-end benefit or documented interoperability need. Validate bounds and pointer rules. Provide safe rejection or a bounded fallback.

**Assessment** — Rule · system · partial · external-memory. Severity high, likelihood unlikely, repair cost high.

**Rationale** — Native storage can outlive its Go owner or hide pressure from the runtime.

**Example** — Expose checked operations on an owned mapping and keep pointer-free payloads inside it.

**Pitfall** — Expose writable slices over an unmapped region or store untracked Go pointers in foreign memory.

**Evidence** — Package inventory, SYS review and comparison with a Go-managed baseline · B22, B23, B34

**Limits** — The analyzer detects direct references to selected mmap APIs. Review cgo, indirect and platform-specific allocators separately.

### MEM-12 · Deterministic release

**Mandatory · Test** — External memory and native allocation

Pair each successful acquisition with exactly one release using the correct allocator. Block new access during shutdown and drain outstanding users. Cover partial construction, cancellation, failure and repeated close. Never depend on finalization for timely release. Define release outcomes for each allocator, including whether failure retains ownership. Invalidate access on transfer or successful release. Retry only when ownership is proven retained and retry is supported. Quarantine uncertain state, surface the fault and stop unsafe reuse.

**Assessment** — Rule · workload · empirical · external-memory. Severity high, likelihood unlikely, repair cost high.

**Rationale** — The collector cannot infer the lifetime of external users. An error can describe a failed operation even after ownership has been consumed.

**Example** — A closing owner rejects new borrows, joins old users and retries only an explicitly retryable retained allocation.

**Pitfall** — An adapter blindly retries every failed release, including one that consumed ownership.

**Evidence** — Lifecycle tests, error injection, race checks and accounting after release · Hold a borrow during close, cancel while blocked, then inject retained, consumed and ambiguous release outcomes · B22, B33, B34

**Limits** — Tests must cover the actual operating system and foreign ABI. Exactly once refers to disposal of ownership. Failed attempts with proven retained ownership may be retried. Unresolved ownership prevents a successful release claim.

### MEM-13 · Total memory

**Required · Test** — External memory and native allocation

Reserve and track external bytes separately. Reconcile Go runtime, process and container accounting with shared mappings and operating system limits. Reserve headroom for transient peaks and reject over-budget allocations. For every external-memory adapter declare a numeric quota and a measured operating envelope, even without the memory-sensitive profile. Exercise contention, denial, rollback and close. Reconcile reservations, in-use bytes, high water and retained balance against the initial ledger. Include the full process and applicable deployment limit in the acceptance decision.

**Assessment** — Rule · workload · empirical · external-memory. Severity high, likelihood unlikely, repair cost moderate.

**Rationale** — The soft Go memory limit excludes many external allocations, including direct memory mappings. Moving allocations outside the Go heap can hide pressure from the runtime controller.

**Example** — Reservation precedes acquisition. Failure rolls back the reservation. After drain the ledger returns to its declared starting balance.

**Pitfall** — The project shows a smaller Go heap yet provides no count of native reservations or peak process use.

**Evidence** — Peak process and container bytes, reservations and external high-water mark · Per-adapter ledger, target limits, peak measurements, fallback budget and closing balance · B21, B22, B33, B34

**Limits** — Virtual address space, resident memory and cgroup charges overlap and must not be blindly added. A bounded adapter test can satisfy this evidence without a general performance profile. Require the full workload protocol when memory-sensitive also applies.

### MEM-14 · Runtime tuning

**Required · Partial** — Programs setting GC or memory policy

Centralize explicit runtime controls in reviewed policy packages. Document defaults, bounds, headroom and rollback. Measure changes to GOGC or GOMEMLIMIT under load. Do not use repeated forced collections to mask unbounded growth. Treat a runtime memory target as soft. Enforce admission separately and include costs outside runtime accounting.

**Assessment** — Rule · system · partial · baseline. Severity moderate, likelihood possible, repair cost moderate.

**Rationale** — An unattainable soft limit can consume CPU in repeated collection cycles.

**Example** — Test an explicit soft limit against the live set and record the latency cost.

**Pitfall** — Call runtime.GC after every request to reduce a dashboard value.

**Evidence** — Policy package review and controlled comparison with defaults · B21, B23, B34, B37

**Limits** — The analyzer detects selected runtime function references. Inspect environment variables and deployment overrides separately.

**Retain only the bytes the caller owns**

```go
func keepPrefix(frame []byte, n int) ([]byte, error) {
	if n < 0 || n > len(frame) || n > maxPayload {
		return nil, errors.New("invalid prefix")
	}
	return slices.Clone(frame[:n]), nil
}
```

A copy costs an allocation but lets the large frame become unreachable when its other owners release it. A three-index slice alone still shares storage.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [32 cgo and Go pointer rules](https://pkg.go.dev/cmd/cgo) · [57 Go garbage collector guide](https://go.dev/doc/gc-guide) · [58 Go runtime metrics](https://pkg.go.dev/runtime/metrics) · [59 Go runtime memory limit](https://pkg.go.dev/runtime/debug#SetMemoryLimit) · [60 Go synchronization pools](https://pkg.go.dev/sync#Pool) · [65 Deterministic concurrent tests](https://pkg.go.dev/testing/synctest) · [71 Linux cgroup v2 memory controller](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html)

## Experiment index

The B numbers identify related study areas. Consult the experiment report for the observations, scope and untested cases. A link alone makes no claim that a directive was exercised or satisfied.

- B01 · Integrity
- B02 · Layout
- B03 · Static analysis
- B04 · Correctness
- B05 · Concurrency
- B06 · Input safety
- B07 · Restricted constructs
- B08 · Dependencies
- B09 · Portability
- B10 · Project adoption
- B11 · Integrity of enforcement
- B12 · Distribution
- B13 · Standards traceability
- B14 · Security controls
- B15 · Authorization and isolation
- B16 · Supply-chain integrity
- B17 · Allocation behaviour
- B18 · Pointer density
- B19 · Memory reuse
- B20 · Memory retention
- B21 · GC and runtime tuning
- B22 · External memory
- B23 · Conformity enforcement
- B24 · Adoption and migration
- B25 · Expression order, conditional effects and octal tokens
- B26 · Signatures, maintainability, lifecycle models and product trace
- B27 · Value equality and foreign text contracts
- B28 · File capabilities, publication and aliases
- B29 · Lock obligations, cancellation and condition predicates
- B30 · Target startup and interrupt routing
- B31 · Upload release, delegation, browser and media boundaries
- B32 · Service inventory and authenticated evidence
- B33 · Uninterrupted workloads, thresholds and native accounting
- B34 · First-order mistakes and paired review exercises
- B35 · Property tests for Go behavior and evidence
- B36 · Coherent decisions, initialization and task handoff
- B37 · Reachability, release and memory admission
- B38 · Canonical input and output across interpreters
- B39 · Transaction isolation and complete retry in PostgreSQL
- B40 · Peer generations, replay and durable effects
- B41 · Partition rights, takeover and continued service
- B42 · Reconstruction of an assurance decision from observations

## References

- [01 · Go language specification](https://go.dev/ref/spec)
- [02 · gofmt command and flags](https://pkg.go.dev/cmd/gofmt)
- [03 · EditorConfig specification](https://spec.editorconfig.org/)
- [04 · Go formatter implementation and tab width](https://go.dev/src/cmd/gofmt/gofmt.go)
- [05 · Go command reference](https://pkg.go.dev/cmd/go)
- [06 · Effective Go](https://go.dev/doc/effective_go)
- [07 · Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [08 · Google Go Style Guide](https://google.github.io/styleguide/go/)
- [09 · Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)
- [10 · golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/)
- [11 · Go documentation comments](https://go.dev/doc/comment)
- [12 · Staticcheck diagnostics](https://staticcheck.dev/docs/checks/)
- [13 · Synchronization primitives](https://pkg.go.dev/sync)
- [14 · golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/)
- [15 · Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive)
- [16 · Error trees, matching and joining](https://pkg.go.dev/errors)
- [17 · Working with errors and API contracts](https://go.dev/blog/go1.13-errors)
- [18 · Gosec security analyzer](https://github.com/securego/gosec)
- [19 · Slice operations and shallow copies](https://pkg.go.dev/slices)
- [20 · Reader and writer contracts](https://pkg.go.dev/io)
- [21 · Database connections, rows and transactions](https://pkg.go.dev/database/sql)
- [22 · Data race detector](https://go.dev/doc/articles/race_detector)
- [23 · Go memory model](https://go.dev/ref/mem)
- [24 · Context propagation and cancellation](https://pkg.go.dev/context)
- [25 · Go fuzzing](https://go.dev/doc/security/fuzz/)
- [26 · JSON decoder and interoperability](https://pkg.go.dev/encoding/json)
- [27 · Security best practices for Go developers](https://go.dev/doc/security/best-practices)
- [28 · OWASP Go Secure Coding Practices Guide](https://owasp.org/projects/go-secure-coding-practices-guide)
- [29 · Avoiding SQL injection risk](https://go.dev/doc/database/sql-injection)
- [30 · HTTP client and server contracts](https://pkg.go.dev/net/http)
- [31 · TLS configuration and verification](https://pkg.go.dev/crypto/tls)
- [32 · cgo and Go pointer rules](https://pkg.go.dev/cmd/cgo)
- [33 · Valid uses of unsafe.Pointer](https://pkg.go.dev/unsafe)
- [34 · Go and JavaScript interoperability](https://pkg.go.dev/syscall/js)
- [35 · Go modules and workspaces](https://go.dev/ref/mod)
- [36 · Go toolchain selection](https://go.dev/doc/toolchain)
- [37 · govulncheck usage and limitations](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
- [38 · golangci-lint v2.16.0 release](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0)
- [39 · MISRA compliance methodology](https://misra.org.uk/compliance/)
- [40 · golangci-lint command reference](https://golangci-lint.run/docs/configuration/cli/)
- [41 · Git attributes and line endings](https://git-scm.com/docs/gitattributes)
- [42 · goimports command](https://pkg.go.dev/golang.org/x/tools/cmd/goimports)
- [43 · Revive rule descriptions](https://github.com/revive-lint/revive/blob/master/RULES_DESCRIPTIONS.md)
- [44 · Go vet analyzers](https://pkg.go.dev/cmd/vet)
- [45 · Go Critic checker catalogue](https://go-critic.com/overview.html)
- [46 · Traversal-resistant filesystem APIs](https://go.dev/blog/osroot)
- [47 · Go language versions and loop variables](https://go.dev/blog/loopvar-preview)
- [48 · Release history and patch versions](https://go.dev/doc/devel/release)
- [49 · SEI CERT C Coding Standard](https://www.sei.cmu.edu/library/sei-cert-c-coding-standard-rules-for-developing-safe-reliable-and-secure-systems-2016-edition/)
- [50 · Barr Group Embedded C Coding Standard](https://barrgroup.com/free-downloads)
- [51 · Go context guidance](https://go.dev/blog/context-and-structs)
- [52 · Go random source for cryptography](https://pkg.go.dev/crypto/rand)
- [53 · Go reflection](https://pkg.go.dev/reflect)
- [54 · Go atomic primitives](https://pkg.go.dev/sync/atomic)
- [55 · Monotonic clocks](https://pkg.go.dev/time#hdr-Monotonic_Clocks)
- [56 · Go structured logging](https://pkg.go.dev/log/slog)
- [57 · Go garbage collector guide](https://go.dev/doc/gc-guide)
- [58 · Go runtime metrics](https://pkg.go.dev/runtime/metrics)
- [59 · Go runtime memory limit](https://pkg.go.dev/runtime/debug#SetMemoryLimit)
- [60 · Go synchronization pools](https://pkg.go.dev/sync#Pool)
- [61 · OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release)
- [62 · OpenSSF project security baseline 2026.08.28](https://baseline.openssf.org/versions/2026-08-28)
- [63 · SLSA 1.2 build requirements](https://slsa.dev/spec/v1.2/build-requirements)
- [64 · Go filesystem handles and Root](https://pkg.go.dev/os)
- [65 · Deterministic concurrent tests](https://pkg.go.dev/testing/synctest)
- [66 · Type and object information](https://pkg.go.dev/go/types)
- [67 · Go unsafe layout and size operations](https://pkg.go.dev/unsafe)
- [68 · OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)
- [69 · OAuth 2.0 Security Best Current Practice](https://www.rfc-editor.org/rfc/rfc9700.html)
- [70 · OpenID Connect RP-Initiated Logout 1.0](https://openid.net/specs/openid-connect-rpinitiated-1_0.html)
- [71 · Linux cgroup v2 memory controller](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html)
- [72 · Go buffered I/O](https://pkg.go.dev/bufio)
- [73 · Constant-time comparisons](https://pkg.go.dev/crypto/subtle)
