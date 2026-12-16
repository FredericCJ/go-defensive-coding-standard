// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package main

import "testing"

func TestBoundAndDrain(t *testing.T) {
	s := start()
	var p phase
	if s.exercise(&p, capacity+1, 4096, capacity+1, false) == nil {
		t.Fatal("accepted unbounded work")
	}
	if err := s.exercise(&p, capacity, 4096, capacity, true); err != nil {
		t.Fatal(err)
	}
	if p.Ops != capacity || len(p.Latency) == 0 {
		t.Fatal("incomplete accounting")
	}
}
