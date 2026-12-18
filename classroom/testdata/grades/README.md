<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Grade importer

A teacher uploads a batch of results. The last line has a typing error.
After the teacher fixes the file, the same upload must still be possible.

## Contract

- The caller exclusively owns an initialized, non-nil grade book.
- Accept at most 4,096 bytes of CSV. Follow Go's CSV quoting and blank
  line rules. An empty batch succeeds without changing the book.
- Each record has a nonempty student identifier and a decimal integer
  accepted by `strconv.Atoi`, in the range 0 to 100 inclusive.
- Compare identifiers exactly. A student can appear only once across
  the old book and the incoming batch.
- Reject an invalid batch with an error. Leave the book unchanged.

Run `go test -count=1 ./starter` here. Fix `starter/lab.go` and repeat
with `-race`. Add a test for a name containing an embedded comma followed
by a malformed record. Explain which state is visible after the call.
