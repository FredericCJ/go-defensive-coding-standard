// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package rc3study compares controlled failure histories with their repairs.
package rc3study

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
)

// Both buyers see the last seat before either commits. Schedule each buyer
// first in turn. The only inventory transition in this model is 1 to 0.
func lastSeat(first int, conditional bool) ([2]bool, int64) {
	var stock atomic.Int64
	stock.Store(1)
	var observed, buyers sync.WaitGroup
	observed.Add(2)
	release := [2]chan struct{}{make(chan struct{}), make(chan struct{})}
	var receipt [2]bool
	firstDone := make(chan struct{})
	for id := range receipt {
		buyers.Go(func() {
			available := stock.Load()
			observed.Done()
			<-release[id]
			if available == 1 {
				if conditional {
					receipt[id] = stock.CompareAndSwap(1, 0)
				} else {
					stock.Store(available - 1)
					receipt[id] = true
				}
			}
			if id == first {
				close(firstDone)
			}
		})
	}
	observed.Wait()
	close(release[first])
	<-firstDone
	close(release[1-first])
	buyers.Wait()
	return receipt, stock.Load()
}

func TestAtomicReceipts(t *testing.T) {
	for first := range 2 {
		// Reading the final stock alone would accept both histories.
		bad, remaining := lastSeat(first, false)
		if bad != [2]bool{true, true} || remaining != 0 {
			t.Fatalf("buyer %d first, expected duplicate sale, got %v with %d left", first, bad, remaining)
		}
		good, left := lastSeat(first, true)
		if !good[first] || good[1-first] || left != 0 {
			t.Fatalf("buyer %d first, wrong receipts %v with %d left", first, good, left)
		}
	}
}

// Hold a cancellation callback inside its borrow. Both orderings synchronize
// every memory access. Only the joined ordering respects the tenant boundary.
func tenantHandoff(ctx context.Context, join bool) (bool, string, string) {
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	buffer := []byte("old")
	entered := make(chan struct{})
	resume := make(chan struct{})
	done := make(chan struct{})
	var seen string
	stop := context.AfterFunc(child, func() {
		defer close(done)
		close(entered)
		<-resume
		seen = string(buffer)
		clear(buffer)
	})
	cancel()
	<-entered
	stopped := stop()
	if !join {
		copy(buffer, "new")
	}
	close(resume)
	<-done
	if join {
		copy(buffer, "new")
	}
	return stopped, seen, string(buffer)
}

func TestCancellationBorrow(t *testing.T) {
	stopped, seen, after := tenantHandoff(t.Context(), false)
	if stopped || seen != "new" || after != "\x00\x00\x00" {
		t.Fatalf("expected stale callback to read and erase the successor, got %t %q %q", stopped, seen, after)
	}
	stopped, seen, after = tenantHandoff(t.Context(), true)
	if stopped || seen != "old" || after != "new" {
		t.Fatalf("joined handoff lost isolation, got %t %q %q", stopped, seen, after)
	}
}

type spoolEntry struct {
	file *os.File
	page []byte
}

// Inspect references in the retained backing array and the handle's actual
// state. No assertion depends on a collection cycle or a finalizer running.
func TestSpoolRetention(t *testing.T) {
	for _, dispose := range []bool{false, true} {
		file, err := os.CreateTemp(t.TempDir(), "invoice-*")
		if err != nil {
			t.Fatal(err)
		}
		const pageSize = 64 << 10
		queue := []*spoolEntry{{file: file, page: make([]byte, pageSize)}}
		if dispose {
			if err = queue[0].file.Close(); err != nil {
				t.Fatal(err)
			}
			clear(queue)
		}
		queue = queue[:0]
		retained := queue[:cap(queue)][0]
		_, statErr := file.Stat()
		if dispose {
			if retained != nil || !errors.Is(statErr, os.ErrClosed) {
				t.Fatalf("drained spool retained entry=%t, stat error=%v", retained != nil, statErr)
			}
			continue
		}
		// Close the deliberately leaked handle after recording the outcome.
		if err = file.Close(); err != nil {
			t.Fatal(err)
		}
		if retained == nil || retained.file != file || len(retained.page) != pageSize || statErr != nil {
			t.Fatalf("expected a retained page and live handle, stat error=%v", statErr)
		}
	}
}
