<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go fixture review

## Advanced operation studies

The B36–B42 [test inventory](resilience-study.md) is separate from
the eight legacy modules. The ordinary test suite includes the Go
counterexamples in `internal/rc3study`. The database fixture lives at
`internal/rc3study/testdata/postgres`. Check that path explicitly with
Go vet, imports, the pinned linter and the typed checker. Its driver
builds a static test binary. Run it only in the temporary cluster with
networking disabled. The serialization error is a required observation.

The separate payroll trial in `internal/closurestudy` deliberately
accepts equal totals without matching the roster. Check both the
beneficiary amounts and the missing or excess keys. The control and
repair must release valid handoffs, including repeated components when
the roster authorizes them. Keep the trial outside the B36–B42 counts.

## Classroom modules

The five additional modules under `classroom/testdata` use matching
starter and solution tests. The harness requires eight passing starter
controls and 23 named starter failures with the expected messages. It
runs all 31 solution tests with race detection. Reject a skip, panic,
race or missing result. Do not merge the starter failures into the lint
expectations for the eight modules below.

## Original fixture inventory

The ordinary root module checks stop at nested module boundaries. The `rc2`
battery therefore inventories 22 Go files, eight module files and one workspace
under `tests/`. It copies the modules to a disposable directory, disables
workspace resolution and network module downloads, and checks each module
with Go 1.26 formatting and imports, `go mod tidy -diff`, `go vet`, the repository
lint profile and the typed GDCS analyzer. Both reference compilers target Linux
amd64 with cgo enabled. All eight modules declare Go 1.26.

The four project modules (`count`, `cli`, `pipeline`, `service`), the security
module and the continuous memory sampler must produce no diagnostics.
The memory experiment must also pass lint. The lists below account for every
expected finding in the two modules that exercise restricted constructs.
The gate compares actual locations and multiplicities, rejects extra or
missing diagnostics and checks the full linter messages. Source movement
requires review of [the expectations](../internal/trials/fixtures.go).

## Five expected lint findings in `rc2/testdata`

The review removed 24 of 29 findings. Repairs included scoped file access,
checked cleanup, error matching, explicit unknown-state handling, validating
the parsed declaration shape and reading the captured array value.

| Source location | Check | Reason for keeping the case |
| --- | --- | --- |
| `language_test.go:16:2` | depguard | CTL-08 compares ordinary calls with the unevaluated operands of `unsafe.Sizeof` and `unsafe.Alignof` on a fixed array. The test uses no pointer conversion. |
| `language_test.go:43:12` | govet nilness | The constant-length range has no iteration variables. The test expects two iterations without evaluating the nil array pointer operand. |
| `language_test.go:50:2` | predeclared | A local function called `len` demonstrates ordinary argument evaluation. Its return value and the call count distinguish it from the built-in. |
| `native.go:5:27` | depguard | cgo adds the `_cgo_unsafe` import after the package clause to implement the SYS-07 test adapter. |
| `native.go:18:8` | depguard | cgo rewrites `import "C"` as a blank import of `unsafe` in its generated Go file. The adapter checks the byte count, bounds the terminator search and frees the C copy. |

To inspect the two generated imports, use `go tool cgo -objdir DIR tests/rc2/testdata/native.go`
with an empty temporary directory. Inspect `DIR/native.cgo1.go` and discard it.
The only handwritten direct import of `unsafe` in these fixtures is the CTL-08 case.

## Typed boundary observations

The analyzer runs without package exemptions. It reports three sites in the
memory experiment twice, once in the package and once in the test build.
The gate therefore expects 12 observations at nine distinct sites.

| Module and source | Directive | Scope of the experiment |
| --- | --- | --- |
| `rc2/testdata/ledger_linux_test.go:113` | MEM-11 | Unmap only after the final borrower leaves. An uncertain result retains the charge. |
| `rc2/testdata/ledger_linux_test.go:120` | MEM-11 | Map a single page after admission to test borrower cancellation and concurrent close. |
| `memory/testdata/main_linux.go:124` | MEM-14 | Force a collection during a separate retention checkpoint after timing, recording its duration separately. |
| `memory/testdata/work_linux.go:35` | MEM-11 | Map an anonymous region only after checking its size and ownership. |
| `memory/testdata/work_linux.go:131` | MEM-11 | Bind the B22 region's release function to the mapping owner. |
| `memory/testdata/work_linux_test.go:42` | MEM-11 | Supply the releaser while checking rejection of invalid sizes. |
| `memory/testdata/work_linux_test.go:47` | MEM-11 | Verify allocation failure leaves no charge. |
| `memory/testdata/work_linux_test.go:56` | MEM-11 | Inject one failed release, verify quarantine and perform one permitted retry. |
| `memory/testdata/work_linux_test.go:100` | MEM-11 | Count the rollback release after cancellation or setup failure. |

After these checks the battery requires 21 passing controls under the race
detector, then applies 17 mutations in the disposable copy. Each designated
test must fail for its recorded reason, with four unaffected controls still
passing. A panic, data race or unrelated failure invalidates the run.

The observations describe isolated test behavior. They grant no production
exceptions and provide no independent GOV-04 review or conformity decision.
