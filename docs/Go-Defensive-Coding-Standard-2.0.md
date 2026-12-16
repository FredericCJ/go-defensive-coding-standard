# Go defensive coding standard

**Revision 2.0 · 16 December 2026**

This is a proposed engineering standard for Go projects. The identifiers, restrictions and severity levels are local policy. It makes no claim of MISRA, CERT, BARR or functional safety certification.

## How to apply the rules

**Scope and precedence** — Apply this standard to first-party Go code, tests, tools and module metadata. Apply domain-specific rules when their features are present. Record why a rule is inapplicable. Test fixtures, generated output, third-party code and target-specific paths have separate checks described below.

**Authority** — The Go specification defines program meaning. The pinned Go formatter controls layout. This document sets project policy for the remaining choices. The selected analyzer diagnostics also block CI. If a diagnostic conflicts with a rule, resolve the discrepancy in review and record the outcome under GOV.

**Mandatory** — The requirement must hold. A false positive needs evidence that the code complies. No risk acceptance can waive the underlying requirement.

**Required** — Follow the rule unless a reviewer approves a documented, bounded deviation. Retain the record, evidence, owner and expiry or review trigger.

**Advisory** — Prefer the recommendation where useful. Exercise engineering judgment. Advisory guidance alone does not block a change.

**Direct** — A tool checks the named property on covered inputs. Test fixtures, exclusions and build selection determine the boundary of the result.

**Partial** — An analyzer flags known patterns. A reviewer must evaluate cases it cannot see, including semantic intent and indirect behavior.

**Test** — A test result or other execution evidence is necessary. Review test adequacy and the target environment. A passing run cannot cover unexecuted paths.

**Review** — A reviewer checks the contract, design or evidence. An editor setting or suggested command may assist without proving compliance.

Each chapter ends with an illustrative excerpt. Excerpts assume surrounding definitions and imports. Reference numbers link to the corresponding sources.

## Contents

- [SRC · Source files and editors](#src)
- [FMT · Braces and layout](#fmt)
- [IMP · Files, packages and imports](#imp)
- [NAM · Identifiers and declarations](#nam)
- [DOC · Documentation and directives](#doc)
- [API · Interfaces and package design](#api)
- [CTL · Control flow and restrictions](#ctl)
- [ERR · Errors and assertions](#err)
- [NUM · Numeric correctness](#num)
- [DAT · Strings, slices and maps](#dat)
- [RES · I/O and resource ownership](#res)
- [CON · Concurrency and synchronization](#con)
- [CTX · Cancellation and service lifetime](#ctx)
- [INP · Parsing and untrusted input](#inp)
- [SEC · Security and diagnostics](#sec)
- [NET · Network and service boundaries](#net)
- [SYS · Restricted language and ABI boundaries](#sys)
- [DEP · Modules and reproducible builds](#dep)
- [TST · Verification and maintenance](#tst)
- [GOV · Deviations and change control](#gov)
- [Operational checks](#operational-checks)
- [Verification examples](#verification-examples)
- [References](#references)

<a id="src"></a>

## SRC · Source files and editors

Editors should preserve program data. Check the bytes on disk as well as the layout a developer sees.

### SRC-01 · Encoding

**Mandatory · Direct** — check-go.py · byte checks

Save source and Go metadata as UTF-8 without a byte order mark, NUL or carriage returns. This keeps tool inputs consistent across operating systems.

### SRC-02 · Line endings

**Mandatory · Direct** — check-go.py · byte checks

Use LF and exactly one terminal LF in each nonempty file. Empty checksum files are allowed. Empty source and manifest files fail validation.

### SRC-03 · Indentation bytes

**Required · Direct** — gofmt · file comparison

Indent Go blocks with one hard tab per level. Preserve the spaces that `gofmt` chooses for alignment. Never expand leading tabs to spaces.

### SRC-04 · Tab stops

**Required · Review** — EditorConfig · inspect editor

Configure a fixed-width editor with tab stops every eight columns. One tab advances to the next stop. Eight columns is the shared display policy.

### SRC-05 · Literal whitespace

**Required · Review** — EditorConfig · diff review

Disable generic whitespace trimming on save for Go files. A trailing space in a multiline raw string can be data. Remove accidental whitespace outside literals with the formatter.

### SRC-06 · Line length

**Advisory · Review** — Editor ruler · review

Aim for 80 display columns after tab expansion. Break at logical boundaries. Preserve readable identifiers, links, directives and test values when wrapping would obscure meaning.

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

<a id="fmt"></a>

## FMT · Braces and layout

Go inserts semicolons at certain line breaks. Moving a brace can change parsing before a formatter gets a chance to run.

### FMT-01 · Canonical output

**Mandatory · Direct** — check-go.py · gofmt

Require an empty `gofmt -l` result and a successful exit from the pinned formatter. Check entire files, including tests. An exit code alone can miss unformatted files.

### FMT-02 · Opening braces

**Mandatory · Direct** — Go parser · gofmt

Place opening braces on the same line as the last token of the function, type or control header. Apply this also to functions with multiline parameter lists.

### FMT-03 · Closing braces

**Mandatory · Direct** — Go parser · gofmt

Align the closing brace with the construct it closes. Join a following alternative on the same line as `} else {` or `} else if condition {`.

### FMT-04 · Spacing and labels

**Required · Direct** — gofmt

Keep formatter output for operators, calls, literals and comments. Align `case` and `default` with `switch` or `select` and indent the case body one level.

### FMT-05 · Statement layout

**Required · Partial** — gofmt · review compact forms

Use one ordinary statement per line and expand control bodies over multiple lines. Omit redundant parentheses and explicit statement separators. Header separators such as those in a three-clause loop are allowed.

### FMT-06 · Wrapped lists

**Required · Partial** — Go parser · gofmt · review

For long argument lists and composite literals, put one logical item per line, add the trailing comma and close on its own line. Keep related short items together only when the grouping is clear.

**Brace placement in a function and a branch**

```go
func nonnegative(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
```

Use Go’s K&R-like attached braces even for function definitions. An Allman-style line break after a closing parenthesis can insert a semicolon.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [02 gofmt command and flags](https://pkg.go.dev/cmd/gofmt) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)

<a id="imp"></a>

## IMP · Files, packages and imports

A package boundary should make dependencies and ownership easy to see in a diff.

### IMP-01 · File names

**Required · Review** — Review · target file list

Use short lowercase filenames with underscores between words. Reserve `_test.go` for tests. Respect `_GOOS.go`, `_GOARCH.go` and combined suffixes. An accidental suffix can exclude a file from a build.

### IMP-02 · Package names

**Required · Partial** — revive · var-naming, exported

Use short lowercase package names without underscores. Prefer domain terms. Avoid vague packages such as `util` and repeating the package name in exported symbols.

### IMP-03 · Import groups

**Required · Partial** — goimports · dependency review

Use one ordinary import declaration. Separate standard library and external paths with a blank line. Sort within groups and review any newly inferred dependency. Keep the special cgo preamble separate.

### IMP-04 · Import exceptions

**Required · Partial** — revive · dot-imports, blank-imports

Avoid dot imports. Explain a blank import at the import site, including which registration it triggers. Use aliases only to resolve collisions or clarify a misleading package name.

### IMP-05 · Go metadata

**Required · Partial** — check-go.py · edit -print, tidy -diff

Keep `go.mod` and `go.work` in the format emitted by their Go edit commands. Let Go own checksum records. Reject unexplained module metadata changes.

### IMP-06 · Fixtures and generated files

**Required · Review** — Diff review · regenerate and compare

Keep byte-sensitive examples under `testdata`. Preserve the standard generation marker on generated Go files. Change their generator and reproduce the output. Do not hide handwritten code behind the marker.

**Deterministic metadata checks**

```sh
go mod edit -print go.mod
go work edit -print go.work
go mod tidy -diff
```

Use explicit paths when several modules share a workspace. The runner compares the printed bytes with the file, without writing the result.

Sources · [02 gofmt command and flags](https://pkg.go.dev/cmd/gofmt) · [05 Go command reference](https://pkg.go.dev/cmd/go) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [42 goimports command](https://pkg.go.dev/golang.org/x/tools/cmd/goimports)

<a id="nam"></a>

## NAM · Identifiers and declarations

Names convey visibility, units and ownership. Look at a name as callers will read it.

### NAM-01 · Word boundaries

**Required · Partial** — revive · var-naming

Use `MixedCaps` for exported identifiers and `mixedCaps` for unexported identifiers, including constants. Use `HTTPClient`, `userID` and `parseURL`. Keep recognized initialisms consistent.

### NAM-02 · Scope and units

**Required · Review** — Review · dimensional meaning

Use short locals only in small scopes. Name the role of persistent state. Give unit-bearing values a unit type or an explicit suffix such as `lengthBytes` or `rateHz`.

### NAM-03 · Shadowing

**Required · Partial** — predeclared · govet/shadow · revive

Do not hide built-ins, imported packages or live outer bindings. Check the scope of `:=` carefully in branches, especially for an outer `err` used after the branch.

### NAM-04 · Receivers

**Required · Partial** — revive · receiver-naming

Use the same short receiver name across methods of a type. Avoid `this`, `self` and unnecessary receiver-name changes. Explain variations in pointer versus value semantics.

### NAM-05 · Error names

**Required · Partial** — revive · error-naming, error-strings

Name sentinel variables `ErrTooLarge` or `errTooLarge` and error types `DecodeError`. Lowercase ordinary error text and omit terminal punctuation so context can be added cleanly.

### NAM-06 · Definitions and constants

**Advisory · Review** — Review · declaration site

Group related declarations. Replace repeated domain literals with typed names. Keep obvious arithmetic identities local. Declare variables close to the first meaningful use.

**Names as callers see them**

```go
type Options struct {
	Timeout       time.Duration
	MaxFrameBytes uint32
}
var ErrTooLarge = errors.New("frame too large")
```

A deadline is an instant. A timeout is a duration. Using distinct types prevents many accidental substitutions.

Sources · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [43 Revive rule descriptions](https://github.com/revive-lint/revive/blob/master/RULES_DESCRIPTIONS.md) · [44 Go vet analyzers](https://pkg.go.dev/cmd/vet)

<a id="doc"></a>

## DOC · Documentation and directives

A caller should be able to use an API correctly without opening its implementation.

### DOC-01 · Documentation comments

**Required · Partial** — revive · exported, package-comments

Document each package and exported declaration, including methods, variables and constants. Begin with the declared name or an appropriate group sentence. Use complete sentences.

### DOC-02 · Caller obligations

**Required · Review** — API review · generated documentation

State zero-value behavior, units, accepted ranges, nil handling, ownership and concurrency guarantees where relevant. Identify which errors callers can inspect and which operations block.

### DOC-03 · Explanatory comments

**Advisory · Review** — Review · check referenced issue

Explain invariants, algorithms, non-obvious costs and the reason for a workaround. Remove obsolete comments and dead code. Link temporary changes to an issue and an owner.

### DOC-04 · Directives

**Required · Partial** — gocheckcompilerdirectives · govet

Use only documented compiler and build directives with correct placement. Keep the blank line after build constraints. Review every new `go:generate`, `go:embed` and compiler directive as a change to build inputs.

### DOC-05 · Executable examples

**Required · Review** — go test · example review

Add examples for nontrivial public contracts. Include deterministic expected output or exercise the same example in a test. Keep examples free of live credentials and external service dependencies.

### DOC-06 · Compatibility

**Required · Review** — API diff · consumer tests

Document behavior changes, including changed error wrapping, serialization and concurrency guarantees. Mark obsolete exported APIs with a `Deprecated:` paragraph and a migration path.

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

Sources · [01 Go language specification](https://go.dev/ref/spec) · [06 Effective Go](https://go.dev/doc/effective_go) · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [11 Go documentation comments](https://go.dev/doc/comment)

<a id="api"></a>

## API · Interfaces and package design

Give every object a clear owner. Keep state, dependencies and initialization visible to readers and tests.

### API-01 · Interfaces

**Required · Review** — Review · demonstrate consumers

Define small interfaces at the point of consumption. Require only methods the caller uses. Return concrete implementations unless callers need interchangeable behavior.

### API-02 · Zero values

**Required · Review** — Review · zero-value and invalid-input tests

Provide a usable zero value when practical. Otherwise require a constructor that checks invariants before returning an object. Document whether a failed call can return partial data.

### API-03 · Initialization

**Required · Partial** — gochecknoinits · initializer review

Avoid `init` functions. Keep package initialization deterministic and free of network, file, environment and goroutine side effects. Inject dependencies through explicit construction.

### API-04 · Mutable globals

**Required · Review** — Review · ownership and race tests

Keep writable state inside an owner. Do not reassign sentinel errors or expose mutable package collections. Synchronize necessary shared state and explain its lifetime.

### API-05 · Method sets

**Required · Partial** — Review · compiler assertions · govet/copylocks

Use pointer receivers for identity, mutation and noncopyable fields. Do not copy synchronization primitives after use. Check important interface contracts at compile time.

### API-06 · Generic APIs

**Advisory · Review** — Review · instantiations

Use a type parameter when it removes real duplication and the operation has a clear type-independent contract. Prefer the narrowest useful constraints. Test multiple concrete types.

**Compile-time interface check**

```go
type Flusher interface {
	Flush() error
}
var _ Flusher = (*Writer)(nil)
```

A pointer receiver means callers must hold the pointer form to implement this interface. The assignment fails at build time if the method set changes.

Sources · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [08 Google Go Style Guide](https://google.github.io/styleguide/go/) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [13 Synchronization primitives](https://pkg.go.dev/sync)

<a id="ctl"></a>

## CTL · Control flow and restrictions

Make each exit and exceptional path visible. Treat invalid states as an expected input to boundary code.

### CTL-01 · Explicit flow

**Required · Partial** — revive · govet · ineffassign · unused

Return explicit values. Deal with errors early and keep the success path shallow. Remove accidental empty blocks, unreachable paths and meaningless assignments.

### CTL-02 · Jumps and switches

**Required · Review** — Control-flow review

Avoid `goto` and `fallthrough`. Combine equivalent cases. Prefer a labeled break to a flag for leaving nested loops when the label makes the destination clear.

### CTL-03 · Enumerations

**Required · Partial** — exhaustive · iotamixing · review

For enum-like expression switches, explicitly handle every distinct declared value and include a default for unknown input. Choose a safe fallback. A default cannot stand in for a missing state.

### CTL-04 · Termination

**Required · Partial** — revive/unconditional-recursion · stress tests

Define a termination condition for every loop and recursion. Bound recursion with input-dependent depth. A service loop needs a shutdown path that can interrupt blocking work.

### CTL-05 · Panics and recovery

**Required · Partial** — forbidigo · panic-path review

Require an approved deviation for direct `panic` or `recover`. Reserve recovery for a documented containment boundary in the same goroutine. Return errors for invalid external input. Review panic-capable Must APIs.

### CTL-06 · Process termination

**Required · Partial** — revive/deep-exit · forbidigo · gocritic

Only the command entry point may decide an exit status. Finish cleanup first. Library functions return errors. Do not use built-in debug printing or fatal logging to bypass cleanup.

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

Sources · [01 Go language specification](https://go.dev/ref/spec) · [06 Effective Go](https://go.dev/doc/effective_go) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [14 golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/) · [15 Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive) · [45 Go Critic checker catalogue](https://go-critic.com/overview.html)

<a id="err"></a>

## ERR · Errors and assertions

A checked error must lead to the right action. Tests should demonstrate what callers observe after failure.

### ERR-01 · Returned errors

**Required · Partial** — errcheck · blank checks enabled

Handle each returned error, including writes, flushes, closes and deferred calls. An explicit discard still needs review and a documented deviation where the checker fires.

### ERR-02 · Assertions

**Required · Partial** — errcheck · assertion checks · review

Use a two-result type assertion or a type switch. Check the result before relying on it. Distinguish a missing key from a legitimate zero value when presence matters.

### ERR-03 · Propagation

**Required · Partial** — nilerr · nilnesserr · revive/error-return

Return the intended error as the last result. Do not return success after detecting failure. Define any partial result. Avoid logging the same incident at every layer.

### ERR-04 · Inspection

**Required · Partial** — errorlint · govet/errorsas

Use `errors.Is` or `errors.As` for causes that can be wrapped. Compare directly only when a documented API contract requires identity. Never branch on human-readable error strings.

### ERR-05 · Wrapping policy

**Required · Review** — API review · error contract tests

Use the %w verb when callers are meant to see the underlying cause. Translate private implementation errors to stable public errors. Omit sensitive details from exposed messages.

### ERR-06 · Typed nil

**Required · Partial** — staticcheck SA4023 · govet/nilness · tests

Return an explicit `nil` interface on success. A typed nil pointer stored in an interface can make it unequal to nil. Test both success and failure paths through the interface.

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

<a id="num"></a>

## NUM · Numeric correctness

Go permits narrowing conversions and defined integer overflow. Neither guarantees that a length, offset or control value remains meaningful.

### NUM-01 · Widths and units

**Required · Review** — Review · cross-target vectors

Use fixed widths and explicit byte order for wire formats and stored data. Use `int` for ordinary indexing after validation. Document units, scaling, rounding and invalid encodings.

### NUM-02 · Conversions

**Required · Partial** — gosec G115 · boundary tests

Prove the source lies within the destination range before narrowing or changing signedness. Check the lower bound too. Perform validation before conversion, including conversion to `int`.

### NUM-03 · Intermediate arithmetic

**Required · Review** — Review · boundary and fuzz tests

Check additions and products before evaluating a potentially overflowing expression. Document deliberate modular arithmetic. Include total sizes, header bytes and alignment adjustments.

### NUM-04 · Division and shifts

**Required · Partial** — govet/shift · numeric tests

Check divisors. Handle the minimum signed integer divided by minus one if overflow matters. Validate variable shift counts against the intended field width and reject invalid negative counts.

### NUM-05 · Floating point

**Required · Review** — Review · nonfinite and endpoint tests

Define rounding and comparison tolerances from the domain. Reject NaN and infinities where values must be finite. Check the range before converting to integers. Preserve exact integers in protocols.

### NUM-06 · Time arithmetic

**Required · Partial** — durationcheck · review · clock tests

Use `time.Duration` for intervals and `time.Time` for instants. Check bounds before scaling external numbers. Use elapsed-time operations for timeouts, keeping wall-clock timestamps for records.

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

Sources · [01 Go language specification](https://go.dev/ref/spec) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [14 golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/) · [18 Gosec security analyzer](https://github.com/securego/gosec)

<a id="dat"></a>

## DAT · Strings, slices and maps

Copying a slice header, map value or interface can leave the underlying data shared. State whether a result is owned or borrowed.

### DAT-01 · Strings

**Required · Review** — Review · invalid and multibyte inputs

Use byte positions for bytes and rune iteration for code points. Validate UTF-8 when the protocol requires it. A rune count is insufficient for display width or user-perceived characters.

### DAT-02 · Slice construction

**Required · Partial** — makezero · gocritic/appendAssign · asasalint

Distinguish length from capacity. When building with `append`, begin at length zero unless existing elements are intentional. Preserve the returned slice. Pass variadic slices with `...` when expansion is intended.

### DAT-03 · Aliasing

**Required · Review** — Review · mutate original after return

Copy when a caller may retain or modify data owned elsewhere. A full slice expression can restrict append capacity but still shares existing elements. Deep-copy nested state as required.

### DAT-04 · Map semantics

**Required · Partial** — staticcheck SA5000 · deterministic tests

Initialize a map before writing. Check key presence where zero is meaningful. Sort keys for deterministic output. Avoid dynamically unhashable interface keys. Synchronize shared mutation.

### DAT-05 · Range semantics

**Required · Review** — Review · capture and mutation tests

Remember that range values are copies. Modify the element by index where needed. Use `:=` for per-iteration bindings under Go 1.22 or later language semantics. Assignment with `=` reuses existing variables.

### DAT-06 · Nil and empty

**Required · Review** — Review · round-trip and retention tests

Specify whether nil and empty slices or maps are equivalent, including in serialized data. Check bounds before slicing. Limit retained backing arrays when a small result outlives a large buffer.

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

Sources · [01 Go language specification](https://go.dev/ref/spec) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [19 Slice operations and shallow copies](https://pkg.go.dev/slices) · [47 Go language versions and loop variables](https://go.dev/blog/loopvar-preview)

<a id="res"></a>

## RES · I/O and resource ownership

Each acquisition creates an obligation. Name the owner and define how partial success, cancellation and cleanup failures are reported.

### RES-01 · Acquisition

**Required · Partial** — staticcheck SA5001 · bodyclose · review

Check the acquisition error before ordinary use or deferring cleanup. Follow the API contract for partial success. Release acquired resources on every subsequent exit unless ownership transfers.

### RES-02 · Deferred calls

**Required · Partial** — revive/defer · govet/defers

Defer cleanup in a scope short enough for the resource budget. Avoid accumulating deferred calls in a long loop. Arguments are evaluated when the defer is registered. Closures may observe later values.

### RES-03 · Finalization

**Required · Partial** — errcheck · injected failures

Handle errors from buffered flush, close, commit and sync when applicable. Preserve the primary error and any material cleanup error. Specify the durability promised to callers.

### RES-04 · Short I/O

**Required · Review** — Review · short-reader and writer tests

Process the bytes returned by a reader before handling its simultaneous error. Use `io.ReadFull` for fixed-size fields. Detect short writes and stop retries that make no progress.

### RES-05 · Database lifetime

**Required · Partial** — sqlclosecheck · rowserrcheck · review

Close rows and statements, check `Rows.Err` after iteration, and commit or roll back transactions according to their contract. Avoid mixing transaction operations with unrelated pool calls.

### RES-06 · Resource budgets

**Required · Review** — Review · saturation and leak tests

Bound open handles, buffered bytes, retries and queue lengths. Define behavior at saturation. Keep untrusted sizes out of unbounded `ReadAll` calls and allocations.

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

Sources · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [16 Error trees, matching and joining](https://pkg.go.dev/errors) · [20 Reader and writer contracts](https://pkg.go.dev/io) · [21 Database connections, rows and transactions](https://pkg.go.dev/database/sql)

<a id="con"></a>

## CON · Concurrency and synchronization

Document ownership and the event that makes a write visible to another goroutine. Timing and typical scheduling are insufficient.

### CON-01 · Data races

**Mandatory · Test** — Race tests · synchronization review

Prevent conflicting unsynchronized access. Use ownership transfer, locks, channels or appropriate atomics. Investigate every observed race. A clean dynamic run covers only executed schedules.

### CON-02 · Locks

**Required · Partial** — govet/copylocks · revive · gocritic

Do not copy a used mutex, wait group or containing object. Keep the critical section small, define lock order and avoid blocking I/O or callbacks under a lock unless proven safe.

### CON-03 · Task accounting

**Required · Partial** — govet/waitgroup · staticcheck SA2000

Register work before waiting can begin. With `WaitGroup.Add`, add before starting the goroutine and pair each entry with `Done`. Functions passed to `WaitGroup.Go` must not panic.

### CON-04 · Channel lifetime

**Required · Review** — Review · close and shutdown tests

Assign a single closing authority. Close only after all sends have ended. Distinguish a closed channel from a zero value where needed. Document any intentional use of nil channels in select.

### CON-05 · Atomics

**Required · Review** — Review · memory model argument

Use typed atomics only for a documented invariant. Do not mix atomic and ordinary accesses to a shared location. Use a lock for coupled fields unless a stronger argument is reviewed.

### CON-06 · Progress

**Required · Test** — Timeout tests · repeated stress runs

Bound parallelism. Test blocked producers, slow consumers and cancellation while a worker waits. Avoid busy spinning. A race-free program can still deadlock, leak workers or starve.

**Count work before launching it**

```go
var wg sync.WaitGroup
for _, job := range jobs {
	wg.Add(1)
	go func() {
		defer wg.Done()
		process(job)
	}()
}
wg.Wait()
```

The owner waits for every worker. Each worker still needs its own termination condition and safe access to shared state.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [12 Staticcheck diagnostics](https://staticcheck.dev/docs/checks/) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [22 Data race detector](https://go.dev/doc/articles/race_detector) · [23 Go memory model](https://go.dev/ref/mem)

<a id="ctx"></a>

## CTX · Cancellation and service lifetime

A goroutine needs an owner, an exit condition and an observable completion event. Passing a context only helps when blocking work observes it.

### CTX-01 · Context arguments

**Required · Partial** — revive/context-as-argument · staticcheck

Pass `context.Context` as the first ordinary parameter, conventionally `ctx`. Never pass nil. Avoid storing request contexts on long-lived objects.

### CTX-02 · Propagation

**Required · Partial** — contextcheck · review

Derive child work from the caller context. Use `Background` only at an ownership root. Treat cancellation detachment as a design decision with a separate deadline and owner.

### CTX-03 · Cancel functions

**Required · Partial** — govet/lostcancel · lifecycle tests

Call the cancel function on every path when a derived operation ends, even if a deadline exists. Keep per-iteration lifetimes short. Make transfers of cancel ownership explicit.

### CTX-04 · Context values

**Required · Partial** — revive/context-keys-type · review

Use private comparable key types for request-scoped metadata. Pass ordinary options and dependencies explicitly. Do not grant authorization based on an unvalidated context value.

### CTX-05 · Blocking operations

**Required · Review** — Review · forced-block tests

For every blocking send, receive, wait or I/O call, identify how shutdown releases it. Pass cancellation to underlying APIs. Avoid abandoning work in a goroutine merely to implement a timeout.

### CTX-06 · Shutdown

**Required · Test** — Integration tests · lifecycle review

Stop accepting work, cancel or drain active operations in the specified order, join workers and release owned resources. Test repeated shutdown, deadline expiry and startup failure.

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

Sources · [07 Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [09 Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [23 Go memory model](https://go.dev/ref/mem) · [24 Context propagation and cancellation](https://pkg.go.dev/context)

<a id="inp"></a>

## INP · Parsing and untrusted input

Validate structure and budgets before interpreting a payload. Keep the same rules at every boundary that handles the same message.

### INP-01 · Trust boundary

**Required · Review** — Review · input contract

Document who controls each input, including configuration, filenames, environment values and messages. Validate type, range, syntax and cross-field invariants before use. Reject ambiguous representations.

### INP-02 · Length fields

**Required · Test** — Boundary tests · fuzzing

Bound the encoded and decoded sizes before allocating. Check the available bytes before slicing. Limit recursion, item counts and decompression output. Define how truncation and trailing data are reported.

### INP-03 · Decoding policy

**Required · Review** — Decoder review · differential tests

Specify unknown and duplicate field handling, case sensitivity, numeric fidelity and invalid Unicode. For a single JSON document check for a second value. DisallowUnknownFields alone does not reject duplicate keys.

### INP-04 · Wire representation

**Required · Review** — Known-answer vectors · protocol review

Choose explicit field sizes, byte order, signedness, version and reserved-bit rules. Encode fields individually. Never serialize the in-memory layout of a Go struct by reinterpreting its address.

### INP-05 · File access

**Required · Partial** — gosec · filesystem tests · review

Constrain externally selected paths to an authorized root. Account for symlinks, races and platform-specific behavior. Use rooted filesystem operations when supported. Lexical cleaning alone cannot confine file access.

### INP-06 · Failure behavior

**Required · Test** — Fuzz and regression tests

Return a documented error for malformed data without panicking or committing partial state. Include empty, oversized, truncated, nested and unexpected inputs in the regression corpus.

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

<a id="sec"></a>

## SEC · Security and diagnostics

Protect the operation at its boundary. Treat logs, error messages, test fixtures and build output as potential disclosure paths.

### SEC-01 · Authorization

**Mandatory · Review** — Access-control review · negative tests

Validate identity and permission for each protected operation and resource. Deny access when required evidence is missing. Test cross-tenant access and privilege changes where applicable.

### SEC-02 · Secrets

**Mandatory · Partial** — gosec G101 · review · secret scanning

Keep live secrets out of source, examples, command lines, logs, panic reports and test artifacts. Use an approved secret source and define replacement and revocation procedures.

### SEC-03 · Cryptography

**Required · Partial** — gosec · security review

Use maintained cryptographic libraries and approved protocols. Use `crypto/rand` for unpredictable values. Define key, nonce and algorithm lifetimes. Reject insecure fallback options.

### SEC-04 · Interpreters

**Required · Partial** — gosec · query and command review

Bind SQL values as parameters. Allowlist selectable identifiers. Pass separate process arguments to a fixed executable. Review option injection, environment and working directory. Use context-aware output escaping.

### SEC-05 · Diagnostics

**Required · Partial** — govet/slog · forbidigo · review

Use structured events with stable field names and bounded, redacted data. Sanitize untrusted text for the destination. Keep public errors useful while limiting internal detail. Avoid duplicate logging.

### SEC-06 · Source integrity

**Required · Partial** — bidichk · source review

Reject misleading bidirectional controls in code. Review visually confusable identifiers and deceptive comments. Represent intentional test sequences with explicit escapes or isolated fixtures.

**A parameterized query**

```go
row := db.QueryRowContext(ctx,
	"SELECT name FROM device WHERE id = ?", id,
)
var name string
if err := row.Scan(&name); err != nil {
	return "", err
}
return name, nil
```

The placeholder syntax is driver-specific. Binding a value does not establish the caller’s authorization to read the record.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [18 Gosec security analyzer](https://github.com/securego/gosec) · [21 Database connections, rows and transactions](https://pkg.go.dev/database/sql) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [28 OWASP Go Secure Coding Practices Guide](https://owasp.org/projects/go-secure-coding-practices-guide) · [29 Avoiding SQL injection risk](https://go.dev/doc/database/sql-injection)

<a id="net"></a>

## NET · Network and service boundaries

Apply these rules to clients, servers and adapters. Define limits for the real transport and workload before accepting a default.

### NET-01 · Time budgets

**Required · Partial** — gosec · deadline and slow-peer tests

Set explicit connection and operation deadlines. Bound request headers, bodies and idle periods. Document alternative liveness controls for streaming sessions. Do not rely on an unbounded default client.

### NET-02 · Peer identity

**Mandatory · Partial** — gosec G402 · negative integration tests

Use authenticated encryption for sensitive network traffic. Verify the expected peer identity and trust chain. Never disable verification for convenience. Test rejection of invalid peers.

### NET-03 · HTTP responses

**Required · Partial** — bodyclose · govet/httpresponse · review

Close acquired response bodies. Interpret status codes explicitly, since transport success includes HTTP error responses. Bound reading and draining. Propagate cancellation through requests.

### NET-04 · Destination policy

**Required · Review** — Network design review · redirect tests

Restrict destinations for user-controlled URLs. Check schemes, resolved addresses and ports at connection time. Reapply policy after redirects. Include proxies and local services in the threat model.

### NET-05 · Retries

**Required · Test** — Fault-injection tests

Retry only when the operation is safe to repeat or protected by an idempotency mechanism. Bound attempts and elapsed time. Apply backoff and observe cancellation. Test ambiguous completion.

### NET-06 · Exposure

**Required · Review** — Exposure review · load tests

Bind listeners intentionally. Protect administrative, metrics and profiling endpoints. Disconnect slow clients within the documented budget. Define shutdown and backpressure behavior.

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

Sources · [20 Reader and writer contracts](https://pkg.go.dev/io) · [24 Context propagation and cancellation](https://pkg.go.dev/context) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [28 OWASP Go Secure Coding Practices Guide](https://owasp.org/projects/go-secure-coding-practices-guide) · [30 HTTP client and server contracts](https://pkg.go.dev/net/http) · [31 TLS configuration and verification](https://pkg.go.dev/crypto/tls)

<a id="sys"></a>

## SYS · Restricted language and ABI boundaries

Keep operations that bypass ordinary Go guarantees in small, owned adapters. State the platform assumptions and test the boundary directly.

### SYS-01 · Unsafe imports

**Required · Partial** — depguard · import and approval review

Prohibit each unapproved direct `unsafe` import in analyzed handwritten code. Confine the import to a narrow adapter. Document the safe implementation considered and why it was inadequate.

### SYS-02 · Pointer validity

**Mandatory · Partial** — govet/unsafeptr, cgocall · specialist review

Follow the permitted `unsafe.Pointer` conversion patterns and cgo pointer rules. Never rely on an integer to retain a Go object. Prove alignment, bounds, liveness and any required pinning.

### SYS-03 · Foreign interfaces

**Required · Review** — ABI contract · specialist review

Require a boundary review for cgo, assembly, dynamic loading, link directives and callbacks. Define ABI, ownership, allocator pairing, thread affinity, error transport and cancellation across the boundary.

### SYS-04 · Portability

**Required · Test** — Target builds · ABI probes

Test supported widths, byte orders and target-specific definitions. Check structure sizes and offsets on both sides of an ABI. Include representative empty, unaligned and maximum buffers where the interface permits them.

### SYS-05 · Reflection

**Required · Review** — Review · malformed type tests

Prefer ordinary typed operations. When reflection is necessary, check validity, kind, assignability and access before use. Never let untrusted input choose arbitrary symbols or methods.

### SYS-06 · WebAssembly and browser code

**Required · Test** — Host integration tests

For browser builds, define who releases callbacks and buffers. Avoid blocking the event loop. Test cancellation, re-entry and disposal in the actual host. A native race job cannot exercise browser-only code.

**Boundary review record**

```text
Interface       ReadFrame
Input           Borrowed bytes, valid during the call
Output          Copy owned by the caller
Lifetime        No retained pointer or callback
Evidence        Native layout probe and boundary tests
```

For each adapter, record enough information for a reviewer to reproduce the lifetime and layout checks.

Sources · [01 Go language specification](https://go.dev/ref/spec) · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [13 Synchronization primitives](https://pkg.go.dev/sync) · [32 cgo and Go pointer rules](https://pkg.go.dev/cmd/cgo) · [33 Valid uses of unsafe.Pointer](https://pkg.go.dev/unsafe) · [34 Go and JavaScript interoperability](https://pkg.go.dev/syscall/js)

<a id="dep"></a>

## DEP · Modules and reproducible builds

Reproduce the release environment independently of an editor workspace. Check module changes with the same care as source changes.

### DEP-01 · Pinned tooling

**Mandatory · Direct** — check-go.py · version checks

Use the approved Go, golangci-lint and govulncheck versions for the reference run. Upgrade by reviewed policy change. The version of the runner is separate from the module’s language version.

### DEP-02 · Module hygiene

**Required · Partial** — go mod tidy -diff · go mod verify

Commit applicable `go.mod` and `go.sum` changes together. Require an empty tidy diff and successful module verification. Inspect replacements, exclusions, tool directives and the minimum Go version.

### DEP-03 · Workspaces

**Required · Review** — Module jobs · workspace integration review

Choose whether `go.work` is a project artifact or local convenience. Test each released module independently with `GOWORK=off`. Also test the integrated workspace when its combined behavior is shipped.

### DEP-04 · Dependency approval

**Required · Review** — Dependency diff · provenance review

Review origin, license, maintenance, transitive costs and security history before adoption. Protect private paths through approved proxy and checksum settings. Do not disable integrity checks globally.

### DEP-05 · Known vulnerabilities

**Mandatory · Partial** — govulncheck -test · triage

Investigate reachable findings in every shipped configuration. The supplied gate blocks reported vulnerabilities. Keep scan date and database provenance. Reflection and dynamic dispatch can limit analysis.

### DEP-06 · Build matrix

**Required · Test** — Target CI matrix · recorded results

Record OS, architecture, toolchain, cgo, tags, linker settings and generated inputs for each release. Build each combination, run representative target tests and retain the resulting evidence.

**Example target split**

```sh
python3 tools/check-go.py --module processor
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  python3 tools/check-go.py --cross --module viewer
```

The native job runs ordinary and race tests. The cross job checks and builds the selected target. A browser test runner is still needed for release.

Sources · [05 Go command reference](https://pkg.go.dev/cmd/go) · [11 Go documentation comments](https://go.dev/doc/comment) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [35 Go modules and workspaces](https://go.dev/ref/mod) · [36 Go toolchain selection](https://go.dev/doc/toolchain) · [37 govulncheck usage and limitations](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) · [48 Release history and patch versions](https://go.dev/doc/devel/release)

<a id="tst"></a>

## TST · Verification and maintenance

Test the contract behind the rule. A test that compiles a package cannot establish that its timing, ownership or failure behavior is correct.

### TST-01 · Baseline

**Mandatory · Test** — CI logs · target inventory

Require a successful build, applicable static checks and tests for every change. Treat tool crashes, missing required jobs and a scan of the wrong target as incomplete evidence.

### TST-02 · Regression tests

**Required · Test** — Review · ordinary test suite

For each corrected defect, reproduce the failing behavior and preserve a regression test. Cover ordinary inputs, boundaries, errors, partial results and externally visible state after failure.

### TST-03 · Fuzzing

**Required · Test** — Scheduled fuzz jobs · saved corpus

Fuzz untrusted parsers, decoders and protocol boundaries. Seed meaningful valid and invalid examples. Assert invariants beyond absence of panic. Keep minimized failures as permanent test cases.

### TST-04 · Concurrency tests

**Required · Test** — go test -race · stress tests

Run race tests on supported native targets. Test simultaneous work, cancellation and shutdown under load. Use explicit synchronization in tests instead of timing guesses. Preserve failure reports.

### TST-05 · Maintainability

**Advisory · Review** — Review · benchmarks and profiles

Split code at changes in responsibility or ownership. Review exceptional nesting, duplication and hot allocations. Justify optimization with measurements. Keep thresholds tied to the actual workload.

### TST-06 · Tool regression

**Required · Test** — tools/test-profile.py · change review

Run the profile fixtures before adoption and on tool or policy changes. Require the clean sample to pass and each intentional defect to trigger its expected analyzer. Investigate drift before updating expectations.

**A focused fuzz run**

```sh
go test -run='^$' -fuzz='^FuzzDecode$' \
  -fuzztime=60s ./internal/decoder
```

Use a real package path and one matching fuzz target. Regular go test runs seed examples. Sustained mutation requires an explicit fuzz run.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [15 Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive) · [22 Data race detector](https://go.dev/doc/articles/race_detector) · [25 Go fuzzing](https://go.dev/doc/security/fuzz/) · [27 Security best practices for Go developers](https://go.dev/doc/security/best-practices) · [38 golangci-lint v2.16.0 release](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0)

<a id="gov"></a>

## GOV · Deviations and change control

Distinguish a defect, an approved deviation and a tool limitation. Preserve the decision and the evidence behind it.

### GOV-01 · Mandatory rules

**Mandatory · Review** — Reviewer sign-off · evidence record

Do not waive a mandatory rule. When a tool misreports compliant code, require independent evidence of compliance and record the false positive before narrowly suppressing it. The underlying rule still applies.

### GOV-02 · Required rules

**Required · Review** — Deviation register · independent approval

Obtain approval before deviating. Record the ID, scope, rationale, risk, alternatives, compensating measures, owner, reviewer and expiry or review trigger. Resolve expired decisions before release.

### GOV-03 · Suppressions

**Required · Partial** — nolintlint · decision ID review

Use a single named linter and the smallest relevant scope. Include the decision ID and explanation. Remove stale directives. Review tool-specific ignore directives, path exclusions and generated markers.

### GOV-04 · Integrity of checks

**Mandatory · Review** — Protected pipeline · change review

Protect configuration and CI changes through independent review. Keep credentials out of untrusted jobs. Never use a blanket suppression, silently downgrade a failing gate or mark tool failure as success.

### GOV-05 · Findings and scope

**Required · Review** — Release record · scope reconciliation

Classify findings as corrected, approved deviation, documented false positive or unresolved. Track vendor, generated and platform-specific code separately. Unresolved blocking findings prevent release.

### GOV-06 · Policy evolution

**Advisory · Review** — Policy diff · regression suite

Review rule precision and developer cost regularly. Promote a new check only with a documented rationale, positive and negative examples and a migration plan. Keep retired IDs reserved.

**A narrowly scoped suppression**

```go
_ = f.Close() //nolint:errcheck // DEV-017 preserves the read error.
```

DEV-017 is an example identifier. The tool checks that an explanation and linter are present. A reviewer checks the actual decision and its validity.

Sources · [10 golangci-lint analyzer directory](https://golangci-lint.run/docs/linters/) · [14 golangci-lint analyzer configuration](https://golangci-lint.run/docs/linters/configuration/) · [15 Exhaustive switch semantics](https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive) · [39 MISRA compliance methodology](https://misra.org.uk/compliance/) · [40 golangci-lint command reference](https://golangci-lint.run/docs/configuration/cli/)

## Operational checks

### 01   Install the baseline

Use Go 1.27.5 with its gofmt, golangci-lint v2.16.0, govulncheck v1.11.0 built from the Go module, Git and Python 3.10 or newer. The native race job requires a supported platform and cgo. Use a controlled runner with a C toolchain. The kit README gives installation details.

### 02   Merge the configuration

Integrate .editorconfig, .gitattributes and .golangci.yml at the Git root. Retain existing language sections. Copy the tools directory and review the included GitLab example. Use eight-column tabs, an 80-column ruler and explicit formatting.

### 03   Check the tools

Run python3 tools/test-profile.py before adoption and whenever tools change. It builds one clean package, introduces twelve defects in temporary files and checks the JSON diagnostics. The faulty functions are never executed.

### 04   Check the repository

Run python3 tools/check-go.py from the Git root. The layout stage checks UTF-8, LF, gofmt, go.mod and go.work. It checks generated Go formatting as well. It skips vendor and testdata directories. Use a clean, complete checkout and check submodules independently.

### 05   Check each module

The runner selects each discovered go.mod with GOWORK=off. It runs tidy -diff, module verification, lint and format checks, build, ordinary and race tests, then govulncheck with tests. The lint profile excludes canonical generated files. Reproduce generated and vendor outputs separately.

### 06   Cover release targets

Repeat with the required tags, OS, architecture and cgo settings. A cross job omits test execution. Add target tests, workspace integration, fuzzing and domain-specific checks. Record exact builds and retain test and vulnerability reports.

### 07   Approve the change

Check docs/review.md and docs/deviations.csv. All enabled findings block until resolved or formally handled. Test checker updates in a separate change, comparing old and new results. Keep source, tool versions and the reviewed policy together.

## Verification examples

These are expected diagnostics for deliberately defective fixtures. The clean package must pass first.

| File | Analyzer | Rule | Defect |
|---|---|---|---|
| layout.go | goimports | FMT-01 | Malformed spacing in a function declaration |
| doc.go | revive | DOC-01 | Exported function without documentation |
| discard.go | errcheck | ERR-01 | Parse error assigned to the blank identifier |
| assertion.go | errcheck | ERR-02 | Unchecked single-result type assertion |
| lock.go | govet | CON-02 | Mutex copied as a function argument |
| nilmap.go | staticcheck | DAT-04 | SA5000 · write to an uninitialized map |
| convert.go | gosec | NUM-02 | G115 · unchecked signed-to-unsigned conversion |
| enum.go | exhaustive | CTL-03 | Named state missing behind a default branch |
| boundary.go | depguard | SYS-01 | Direct import of unsafe |
| panic.go | forbidigo | CTL-05 | Explicit call to panic |
| init.go | gochecknoinits | API-03 | Hidden initialization through init |
| waiver.go | nolintlint | GOV-03 | Suppression without an explanation |

The YAML passed schema and name checks against v2.16.0. EditorConfig and Git attribute behavior was exercised on sample paths. The helper scripts were checked with simulated tool outputs. No Go compiler was available in the delivery environment. Run the included profile tests on the pinned tools before adoption.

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
