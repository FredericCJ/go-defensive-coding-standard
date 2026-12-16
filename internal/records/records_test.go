// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package records

import "testing"

func TestCheck(t *testing.T) {
	for _, pair := range []struct{ language, good, bad string }{
		{"ini", "[*.go]\ntab_width = 8", "[*.go\ntab_width = 8"},
		{"json", `{"k":true}`, `{"k":true,"k":false}`},
		{"yaml", "a: 1", "- 1"},
		{"toml", "a = [1, 2]", "a = [1, 2"},
		{"gomod", "module example.com/test\n", "go go\n"},
		{"sh", "exit 42", "for i in"},
	} {
		if err := Check(t.Context(), pair.language, pair.good); err != nil {
			t.Errorf("%s: %v", pair.language, err)
		}
		if Check(t.Context(), pair.language, pair.bad) == nil {
			t.Errorf("accepted invalid %s", pair.language)
		}
	}
}
