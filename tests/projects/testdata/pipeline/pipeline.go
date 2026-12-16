// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package pipeline filters binary payloads from an in-process event bus.
package pipeline

import (
	"context"
	"slices"
	"sync"
)

// Lookup returns an independent copy of a named byte slice of at most 1024
// bytes. Missing keys, typed nils and other types are rejected. Callers own
// the map and must prevent concurrent mutation until the call returns.
func Lookup(fields map[string]any, key string) ([]byte, bool) {
	payload, ok := fields[key].([]byte)
	if !ok || payload == nil || len(payload) > 1024 {
		return nil, false
	}
	return slices.Clone(payload), true
}

// Filter forwards copies of valid "data" fields through two workers. Sending a
// record transfers exclusive ownership to the workers. Output order is arbitrary.
// Closing input drains pending work. Canceling ctx may drop pending work and
// may race with a final delivery. A caller abandoning output must cancel ctx.
// Output closes after both workers terminate.
func Filter(ctx context.Context, input <-chan map[string]any) <-chan []byte {
	output := make(chan []byte)
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() {
			for ctx.Err() == nil {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-input:
					if !ok {
						return
					}
					if value, found := Lookup(item, "data"); found {
						select {
						case output <- value:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		})
	}
	go func() {
		workers.Wait()
		close(output)
	}()
	return output
}
