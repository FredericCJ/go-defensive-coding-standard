<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Equipment desk

Two rooms each have four cameras. One clerk serves all requests in
sequence. The clerk may finish a booking even if the reply is lost.

## Contract

- Start with four free cameras in each of East and West. Accept positive
  quantities only. A request carries a nonempty operation identifier.
- Each room issues its own identifiers. Both rooms may use the same value.
- A successful request reserves the quantity once. A matching retry
  returns success even after all stock has been reserved.
- Reject a changed quantity under an already successful operation.
  A failed request changes neither stock nor earlier receipts.
- Keep receipts for this exercise's entire session.

Run `go test -count=1 ./starter`. Fix `starter/lab.go` and repeat with
`-race`. Add a test with an intervening booking before the original
request returns. Explain whether the order of replies matters.
