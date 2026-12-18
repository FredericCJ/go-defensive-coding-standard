// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package rc3study

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// Split the indivisible remainder in stable payee order. Reverse the
// original entries rather than recalculating under a new payee order.
func TestLedgerResidual(t *testing.T) {
	lost := 0
	for cents := range int64(101) {
		for n := int64(1); n <= 8; n++ {
			if n*(cents/n) != cents {
				lost++
			}
			var journal [8]int64
			remaining := cents
			for i := range n {
				part := cents / n
				if i < cents%n {
					part++
				}
				journal[i] = part
				remaining -= part
				if remaining < 0 || part < 0 {
					t.Fatal("negative balance")
				}
			}
			if remaining != 0 {
				t.Fatal("money lost while splitting")
			}
			for _, part := range journal {
				remaining += part
			}
			if remaining != cents {
				t.Fatal("reversal changed total")
			}
		}
	}
	if lost != 530 {
		t.Fatalf("independently truncated shares lost money in %d cases", lost)
	}
}

// A callback can wait for the only connection held by its caller. Bound
// that wait in virtual time so a successful callback cannot be inferred
// from the caller eventually returning.
func TestLeaseCycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		seats := make(chan struct{}, 1)
		seats <- struct{}{}
		nested := func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-seats:
				seats <- struct{}{}
				return nil
			}
		}
		<-seats
		ctx, stop := context.WithTimeout(t.Context(), time.Second)
		if err := nested(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("unbounded call should have stalled: %v", err)
		}
		stop()
		seats <- struct{}{}
		retry, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if err := nested(retry); err != nil || len(seats) != 1 {
			t.Fatalf("failed to return the loan: %v", err)
		}
	})
}
