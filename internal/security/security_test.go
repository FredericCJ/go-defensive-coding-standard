// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package security

import (
	"testing"
)

func TestPopulation(t *testing.T) {
	t.Setenv("GDCS_HOME", "../..")
	scope := []string{"service", "open-source", "distribution"}
	gaps, err := Report(scope, nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	counts, ok := gaps["counts"].(map[string]int)
	if !ok || counts["missing"] != 284 || gaps["status"] != "incomplete" {
		t.Fatalf("wrong gap assessment %v", counts)
	}
	for _, name := range []string{"unknown", "v5.0.0-1.1.1"} {
		invalid := object{name: object{"status": "verified", "evidence": " ", "rationale": "missing attachment"}}
		if _, reportErr := Report(scope, invalid, "", nil); reportErr == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
