<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Sensor collector

A device lends the collector a slice of a larger working buffer. It
reuses that buffer as soon as the call returns. One process serves
several devices in sequence.

## Contract

- Keep at most 64 payload bytes in the collector. Snapshots belong to
  the caller and have a separate lifetime.
- Append samples in order. Reject an over-budget append without changing
  the retained payload. Empty samples are permitted.
- The device must be free to edit its own storage after every call.
  A caller can edit its snapshot without changing retained data.
- Reset releases the logical contents and erases the collector's owned
  backing storage before switching devices. Calls are serialized.

Run `go test -count=1 ./starter`. Fix `starter/lab.go` and repeat with
`-race`. Add a test that keeps an earlier snapshot across reset and a
second device's first sample. Identify each buffer owner.
