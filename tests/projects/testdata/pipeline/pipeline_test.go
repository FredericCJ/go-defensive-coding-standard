// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package pipeline

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestLookup(t *testing.T) {
	var nilBytes []byte
	for _, fields := range []map[string]any{
		nil, {}, {"x": nilBytes}, {"x": true}, {"x": make([]byte, 1025)},
	} {
		if value, ok := Lookup(fields, "x"); ok || value != nil {
			t.Fatal("invalid data accepted")
		}
	}
	if value, ok := Lookup(map[string]any{"x": []byte{}}, "x"); !ok || value == nil {
		t.Fatal("empty slice rejected")
	}
	raw := []byte{23}
	value, ok := Lookup(map[string]any{"x": raw}, "x")
	raw[0] = 42
	if !ok || len(value) != 1 || value[0] != 23 {
		t.Fatal("copy aliases input or changed contents")
	}
}

func TestDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		input := make(chan map[string]any)
		output := Filter(t.Context(), input)
		go func() {
			defer close(input)
			input <- nil
			for i := byte(0); i < 100; i++ {
				input <- map[string]any{"data": []byte{i}}
			}
		}()
		seen := make(map[byte]bool)
		for value := range output {
			if len(value) != 1 || value[0] >= 100 || seen[value[0]] {
				t.Error("invalid or repeated item")
				continue
			}
			seen[value[0]] = true
		}
		if len(seen) != 100 {
			t.Errorf("received %d distinct values", len(seen))
		}
	})
}

func TestCancel(t *testing.T) {
	for _, busy := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			input := make(chan map[string]any)
			output := Filter(ctx, input)
			if busy {
				go func() {
					for {
						select {
						case <-ctx.Done():
							return
						case input <- map[string]any{"data": []byte{23}}:
						}
					}
				}()
			}
			// Workers are either waiting for input or blocked on output.
			synctest.Wait()
			cancel()
			cancel()
			synctest.Wait()
			select {
			case _, ok := <-output:
				if ok {
					t.Error("output still active")
				}
			default:
				t.Error("shutdown incomplete")
			}
		})
	}
}
