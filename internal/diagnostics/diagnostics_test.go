// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package diagnostics

import (
	"slices"
	"testing"
)

func TestMapping(t *testing.T) {
	for _, tc := range []struct {
		tool, msg string
		ids       []string
	}{
		{"errcheck", "Error return value is not checked", []string{"ERR-01", "ERR-02"}},
		{"forbidigo", "called `panic`", []string{"CTL-05"}},
		{"other", "unfamiliar message", []string{"GOV-05"}},
	} {
		if ids := IDs(tc.tool, tc.msg); !slices.Equal(tc.ids, ids) {
			t.Errorf("mapped %q to %v", tc.msg, ids)
		}
	}
}
