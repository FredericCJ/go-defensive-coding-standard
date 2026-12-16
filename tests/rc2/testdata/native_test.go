// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"errors"
	"math"
	"testing"
)

func TestB27ForeignBuffer(t *testing.T) {
	for _, s := range []string{"", "a\x00b", "λ"} {
		got, err := readNative([]byte(s), len(s), false)
		if err != nil || got != s {
			t.Fatal("SYS-07 counted data")
		}
		got, err = terminatedRoundTrip(s)
		if s == "a\x00b" {
			if !errors.Is(err, errBounds) {
				t.Fatal("SYS-07 truncated name")
			}
		} else if err != nil || got != s {
			t.Fatal("SYS-07 terminated data")
		}
	}
	for _, tc := range []struct {
		s string
		n int
	}{
		{"ab", 2}, {"a\x00b\x00", 4}, {"", 0}, {"a\x00", 1}, {"a\x00", 3}, {"a\x00", -1},
	} {
		if _, err := readNative([]byte(tc.s), tc.n, true); !errors.Is(err, errBounds) {
			t.Fatal("SYS-07 invalid input", tc)
		}
	}
}

// Define a domain where signed zero denotes one key and NaN has no key.
func key(x float64) (uint64, bool) {
	if math.IsNaN(x) {
		return 0, false
	}
	if x == 0 {
		return 0, true
	}
	return math.Float64bits(x), true
}

func TestB27Equality(t *testing.T) {
	z := math.Copysign(0, -1)
	if z != 0 || math.Float64bits(z) == math.Float64bits(0) {
		t.Fatal("invalid fixture")
	}
	plain, ok := key(0)
	negative, ok2 := key(z)
	one, ok3 := key(1)
	_, accepted := key(math.NaN())
	if !ok || !ok2 || !ok3 || plain != negative || one == plain || accepted {
		t.Fatal("DAT-07 inconsistent key")
	}
}
