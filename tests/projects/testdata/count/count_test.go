// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package count

import (
	"errors"
	"strconv"
	"testing"
)

func TestCount(t *testing.T) {
	for input, expected := range map[string]uint16{"0": 0, "1": 1, "65535": 65535} {
		if value, err := Parse(input); err != nil || value != expected {
			t.Errorf("Parse(%q) = %d, %v", input, value, err)
		}
	}
	for _, input := range []string{"", "00", "-1", "65536", "1e3", " 1", "1\n", "1_0", "９", "\xff"} {
		if value, err := Parse(input); !errors.Is(err, ErrInvalid) || value != 0 {
			t.Errorf("invalid count %q returned %d, %v", input, value, err)
		}
	}
}

// Independent grammar and lexicographic bound avoid repeating Parse's conversion.
func valid(s string) bool {
	if len(s) == 0 || len(s) > 5 || (len(s) == 5 && s > "65535") {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) == 1 || s[0] != '0'
}

func FuzzParse(f *testing.F) {
	for _, seed := range []string{"", "01", "0", "65535", "65536", "1\x00", "+1", "１", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		value, err := Parse(input)
		if !valid(input) {
			if !errors.Is(err, ErrInvalid) || value != 0 {
				t.Fatal("invalid input did not produce zero and ErrInvalid")
			}
			return
		}
		if err != nil || strconv.FormatUint(uint64(value), 10) != input {
			t.Fatalf("valid count did not round-trip: %d, %v", value, err)
		}
	})
}
