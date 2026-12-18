<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Five Go debugging labs

A lab starts with a small program that compiles and almost works. Predict
what a user will see, then check your prediction. Explain the first violated
contract before changing the code. A single edit may repair several tests.

| Lab | Question | Related directives |
|---|---|---|
| [Grade importer](testdata/grades/README.md) | What should remain after a bad final row? | DAT-04, INP-02, INP-06 |
| [Marking assignments](testdata/assignments/README.md) | Which task did each worker actually process? | DAT-05, NUM-04, CON-03, CTX-02 |
| [Equipment desk](testdata/reservations/README.md) | What happens if a receipt gets lost? | SEC-10, NET-05 |
| [Print order](testdata/files/README.md) | How much of a file did the reader consume? | RES-04, INP-02, INP-03 |
| [Sensor collector](testdata/telemetry/README.md) | Who can still change the bytes? | DAT-03, MEM-01, MEM-07 |

## Work through a lab

Use an unpacked copy. The five modules use the Go standard library and
declare Go 1.26. Run the same exercises with Go 1.26.12 and 1.27.5.
The reference environment is Linux amd64 with cgo and a C compiler
for the race detector. No exercise requires a service or a network connection.

From this directory, choose a project. Replace `grades` with any lab's
directory name. Keep the original files for comparison.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
cd testdata/grades
go test -count=1 ./starter
```

The starter should fail. Read the local README and one failing test.
Edit only your copy of `starter/lab.go`. Keep the package and function
signatures. Write an extra boundary test in your copy and explain which
failure it prevents. Then run the following checks.

```sh
gofmt -w starter/lab.go
go vet ./starter
go test -race -count=1 ./starter
```

After your tests pass, compare your approach with the code and notes
in the separate `solution` directory. The original starter and solution
ship with identical tests.

```sh
go test -race -count=1 ./solution
```

## Instructor verification

In a clean source checkout run `go test -count=1 ./classroom` from the
repository root. The Go harness copies each module into temporary storage,
checks that the two test files match, verifies every expected starter
failure and its diagnostic, and runs every solution under the race detector.
The harness expects original starter defects. Use a separate copy for
student edits.

| Project | Starter failures | Starter passes | Solution passes |
|---|---:|---:|---:|
| grades | 5 | 1 | 6 |
| assignments | 3 | 2 | 5 |
| reservations | 3 | 2 | 5 |
| files | 7 | 2 | 9 |
| telemetry | 5 | 1 | 6 |
| Total | 23 | 8 | 31 |

The starter defects are intentional contract violations. They need no
lint suppressions or analyzer exemptions. These labs combine mistakes.
Several tests may fail for one cause. Keep their outcomes separate from
single-mutation detection rates. A passing race run covers only the
schedules actually exercised.
