<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Marking assignments

A department schedules one marking task per assignment. A worker
converts each estimated duration into bookable 15-minute slots.

## Contract

- Accept at most 32 estimates. Each must be between 1 and 1,440 minutes.
  Validate the complete batch before launching workers.
- Round each duration up to whole slots. Preserve the input order and
  repeated durations. Keep one concurrent worker per accepted item.
- Return a cancellation error if cancellation is already observable
  on entry or at the final check before publishing the results.
- Wait for every launched worker. Return no partial result on error.
  This model uses bounded, local arithmetic with no blocking external calls.

Run `go test -count=1 ./starter`. Fix `starter/lab.go` and repeat with
`-race`. Add a test for 1, 15 and 1,440 minutes together. Explain how
the result might be wrong even when the race detector is quiet.
