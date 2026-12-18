// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package telemetry

import (
	"bytes"
	"testing"
)

func collect(t *testing.T, c *collector, sample []byte) {
	t.Helper()
	if err := c.add(sample); err != nil {
		t.Fatal(err)
	}
}

func TestWholeBudget(t *testing.T) {
	c := newCollector()
	block := bytes.Repeat([]byte{1}, limit)
	collect(t, c, block)
	if !bytes.Equal(c.snapshot(), block) {
		t.Fatal("exact budget failed")
	}
}
func TestBorrow(t *testing.T) {
	c := newCollector()
	input := []byte("A0")
	collect(t, c, input)
	input[0] = 'Z'
	if string(c.snapshot()) != "A0" {
		t.Fatal("sensor overwrite changed the reading")
	}
}
func TestSnapshot(t *testing.T) {
	c := newCollector()
	collect(t, c, []byte("B7"))
	view := c.snapshot()
	view[1] = '3'
	if string(c.snapshot()) != "B7" {
		t.Fatal("caller edited the collector")
	}
}
func TestCombinedBudget(t *testing.T) {
	c := newCollector()
	first := bytes.Repeat([]byte{2}, limit-1)
	collect(t, c, first)
	if err := c.add([]byte{1, 2}); err == nil || !bytes.Equal(c.snapshot(), first) {
		t.Fatal("batch crossed the memory budget")
	}
}
func TestSpareCapacity(t *testing.T) {
	c := newCollector()
	frame := []byte("P9")
	collect(t, c, frame[:1])
	collect(t, c, []byte("0"))
	if string(frame) != "P9" {
		t.Fatal("next append overwrote bytes outside the submitted view")
	}
}
func TestReset(t *testing.T) {
	c := newCollector()
	collect(t, c, []byte("private"))
	c.reset()
	// Inspect internal storage as a white-box test. No borrow crosses reset.
	backing := c.data[:cap(c.data)]
	if len(c.data) != 0 || bytes.Count(backing, []byte{0}) != len(backing) {
		t.Fatal("old tenant bytes survived reset")
	}
}
