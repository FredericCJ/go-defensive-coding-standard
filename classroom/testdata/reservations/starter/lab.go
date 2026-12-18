// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package reservations models equipment checkout under a single clerk.
package reservations

import "errors"

type desk struct {
	free     map[string]int
	receipts map[string]int
}

func openDesk() *desk {
	return &desk{free: map[string]int{"East": 4, "West": 4}, receipts: make(map[string]int)}
}

// reserve accepts an operation ID that may be retried after a lost reply.
func (d *desk) reserve(room, operation string, n int) error {
	if operation == "" || n <= 0 || n > d.free[room] {
		return errors.New("invalid booking or insufficient stock")
	}
	if _, ok := d.receipts[operation]; ok {
		return nil
	}
	d.free[room] -= n
	d.receipts[operation] = n
	return nil
}
