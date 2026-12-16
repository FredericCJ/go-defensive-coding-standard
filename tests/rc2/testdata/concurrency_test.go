// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
)

func TestB29Waiters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		cond := sync.NewCond(&mu)
		closed := false
		count, consumed, exited := 0, 0, 0
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				mu.Lock()
				defer mu.Unlock()
				for count == 0 && !closed {
					cond.Wait()
				}
				if !closed {
					count--
					consumed++
				}
				exited++
			})
		}
		synctest.Wait()
		mu.Lock()
		count = 1
		mu.Unlock()
		cond.Broadcast()
		synctest.Wait()
		mu.Lock()
		if consumed != 1 || exited != 1 || count != 0 {
			t.Error("CON-07 predicate lost", consumed, exited, count)
		}
		closed = true
		cond.Broadcast()
		mu.Unlock()
		wg.Wait()
		if exited != 2 || consumed != 1 {
			t.Fatal("CON-07 shutdown", consumed, exited)
		}
	})
}

func TestB29Cancellation(t *testing.T) {
	for _, early := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var mu sync.Mutex
			cond := sync.NewCond(&mu)
			done := make(chan struct{})
			if early {
				cancel()
			}
			go func() {
				mu.Lock()
				defer mu.Unlock()
				for ctx.Err() == nil {
					cond.Wait()
				}
				close(done)
			}()
			synctest.Wait()
			if !early {
				// Simulate a missing notification. Recover explicitly so no
				// sleeper can escape the test and no wall-clock sleep is needed.
				cancel()
				synctest.Wait()
				select {
				case <-done:
					t.Fatal("invalid stranded waiter fixture")
				default:
				}
				mu.Lock()
				cond.Broadcast()
				mu.Unlock()
			}
			<-done
		})
	}
}

func TestB29Handoff(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		var mu sync.Mutex
		mu.Lock()
		if mu.TryLock() {
			t.Fatal("CON-02 recursive acquisition")
		}
		ctx, cancel := context.WithCancel(t.Context())
		handoff := make(chan struct{})
		joined := make(chan struct{})
		if cancelled {
			cancel()
		} else {
			go func() {
				<-handoff
				<-ctx.Done()
				mu.Unlock()
				close(joined)
			}()
		}
		select {
		case handoff <- struct{}{}:
			// After acceptance cancellation cannot reassign cleanup.
			cancel()
			<-joined
		case <-ctx.Done():
			mu.Unlock()
		}
		if !mu.TryLock() {
			t.Fatal("CON-02 release lost")
		}
		mu.Unlock()
		cancel()
	}
}
