// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package telemetry collects bytes from one sensor at a time.
package telemetry

import (
	"errors"
	"slices"
)

const limit = 64

type collector struct{ data []byte }

func newCollector() *collector { return &collector{data: make([]byte, 0, limit)} }

func (c *collector) add(sample []byte) error {
	if len(sample) > limit-len(c.data) {
		return errors.New("sample exceeds remaining capacity")
	}
	c.data = append(c.data, sample...)
	return nil
}

func (c *collector) snapshot() []byte { return slices.Clone(c.data) }

func (c *collector) reset() {
	clear(c.data[:cap(c.data)])
	c.data = c.data[:0]
}
