// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package reservations models equipment checkout under a single clerk.
package reservations

import "errors"

type booking struct{ room, operation string }

type desk struct {
	free     map[string]int
	receipts map[booking]int
}

func openDesk() *desk {
	return &desk{free: map[string]int{"East": 4, "West": 4}, receipts: make(map[booking]int)}
}

// reserve accepts an operation ID that may be retried after a lost reply.
func (d *desk) reserve(room, operation string, n int) error {
	if operation == "" || n <= 0 {
		return errors.New("invalid booking")
	}
	key := booking{room: room, operation: operation}
	if prior, ok := d.receipts[key]; ok {
		if prior != n {
			return errors.New("quantity changed on retry")
		}
		return nil
	}
	if n > d.free[room] {
		return errors.New("insufficient stock")
	}
	d.free[room] -= n
	d.receipts[key] = n
	return nil
}
