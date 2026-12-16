// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package memory

import (
	"slices"
	"testing"
)

func TestLimits(t *testing.T) {
	for _, v := range []struct{ pin, expected string }{{"0,1", "0-1"}, {"3,7", "3,7"}, {"1,1", ""}, {"4,2", ""}, {"-1,8", ""}, {"0,1,2", ""}} {
		t.Setenv("GDCS_MEMORY_CPUS", v.pin)
		got, err := cpuSet()
		if v.expected != got || (err == nil) != (v.expected != "") {
			t.Errorf("%s -> %s %v", v.pin, got, err)
		}
	}
	if limit("B21", "B") != 32 || limit("B21", "A") != 160 || order(1) != "BA" || order(2) != "AB" {
		t.Fatal("protocol drift")
	}
}
func TestObservation(t *testing.T) {
	s := observation{Ops: 32, Ns: 32_000_000, P50Ns: 1, P99Ns: 25_000_000, CheckpointNs: 1, Live: mib, Scan: 500, External: 8 * mib, RSS: 200 * mib, Cgroup: 224 * mib}
	if err := s.check("B22", "B", 32); err != nil {
		t.Fatal(err)
	}
	if err := s.check("B22", "A", 32); err == nil {
		t.Fatal("accepted unaccounted bytes")
	}
	s.P99Ns++
	if err := s.check("B22", "B", 32); err == nil {
		t.Fatal("accepted latency above limit")
	}
	if !slices.Contains(common(), "--network=none") {
		t.Fatal("workload requires isolation")
	}
}
