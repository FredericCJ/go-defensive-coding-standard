<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Print order

A student uploads a small JSON file to a printer. The caller supplies a
finite, contract-respecting Go reader. Its fragment boundaries can vary.

## Contract

- Accept at most 128 bytes including JSON whitespace.
- Accept exactly one JSON object with one member. Its decoded name must
  equal `pages` with that exact case. The value must be an integer token
  in the range 1 to 999. Reject additional members or documents.
- Retain all valid input bytes regardless of how reads split the file.
  Preserve underlying read failures and return zero pages on any error.
- Stop with an error after three consecutive empty reads without progress.

Run `go test -count=1 ./starter`. Fix `starter/lab.go` and repeat with
`-race`. Add a test for a valid file followed by a read failure. Explain
when the printer may first trust the page count.
