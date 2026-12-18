// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func encodeFixture(t *testing.T, v any) []byte {
	t.Helper()
	wire, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return wire
}

// Model only two duties so the oracle can enumerate all permitted job and
// claim combinations. Signatures are exercised in the separate matrix tests.
func FuzzRC2Release(f *testing.F) {
	home := f.TempDir()
	f.Setenv("GDCS_HOME", home)
	if err := os.Mkdir(filepath.Join(home, "docs"), 0o700); err != nil {
		f.Fatal(err)
	}
	const register = `{"directives":[{"id":"GOV-01","level":"Mandatory","profiles":["baseline"]},{"id":"SEC-10","level":"Required","profiles":["service"]}]}`
	if err := os.WriteFile(filepath.Join(home, "docs/directives.json"), []byte(register), 0o600); err != nil {
		f.Fatal(err)
	}
	for i := byte(0); i < 12; i++ {
		f.Add(byte(0), i, byte(0))
		f.Add(byte(0), byte(0), i)
	}
	f.Add(byte(4), byte(0), byte(0))
	f.Add(byte(28), byte(0), byte(0))
	f.Add(byte(30), byte(0), byte(0))
	f.Add(byte(31), byte(0), byte(0))
	f.Add(byte(18), byte(0), byte(0))
	f.Fuzz(func(t *testing.T, flags, jobEdit, reportEdit byte) {
		m := matrix{reviewer: "peer", trust: Trust{Runners: map[string]string{"ci": "fixture", "peer": "reviewer"}}, policy: checkio.Sum([]byte("policy")), edition: "5.0.0-pilot", revision: strings.Repeat("a", 40)}
		roles := []string{"library", "command", "service", "worker"}
		role := roles[flags&3]
		race, alternate := "race", "race-review"
		if flags&32 != 0 {
			race, alternate = alternate, race
		}
		jobs := object{"review": "ci", "configuration": "ci", "execution": "ci", race: "ci"}
		claims := []any{}
		for i, claim := range []string{"integrity", "readiness", "attainment"} {
			if flags&(4<<i) != 0 {
				claims = append(claims, claim)
				jobs[claim] = "ci"
			}
		}
		mode := jobEdit % 12
		switch mode {
		case 1:
			delete(jobs, "configuration")
		case 2:
			delete(jobs, "execution")
		case 3:
			delete(jobs, "review")
		case 4:
			delete(jobs, race)
		case 5:
			jobs[alternate] = "ci"
		case 6:
			jobs[race] = "peer"
		case 7:
			jobs["review"] = "stranger"
		case 8:
			claims = append(claims, "integrity", "integrity")
		case 9:
			jobs["extra"] = "ci"
		case 10:
			claims = append(claims, "consistency")
		case 11:
			jobs["execution"] = nil
		default: // Preserve planned jobs.
		}
		caps := []any{}
		service := role == "service"
		if service {
			caps = append(caps, "network-service")
		}
		subject := checkio.Sum([]byte("binary"))
		scope := object{"revision": m.revision, "manifest": checkio.Sum([]byte("manifest")), "subject": subject,
			"standard": m.edition, "policy": m.policy, "target": "linux/amd64", "go": "1.26.12", "tags": "", "cgo": "0",
			"modules": object{".": "1.26.0"}, "inputs": object{"config": checkio.Sum([]byte("config"))}, "tools": object{"go": checkio.Sum([]byte("compiler"))}}
		row := object{"id": "demo", "target": scope["target"], "role": role, "subject": subject, "environment": checkio.Sum([]byte("environment")),
			"configuration": checkio.Sum(encodeFixture(t, scope)), "jobs": jobs, "claims": claims, "capabilities": caps}
		v, err := m.variant(row)
		// Claim bits in increasing order: integrity, readiness, attainment.
		claimMask := (flags >> 2) & 7
		permitted := claimMask < 2 || (service || role == "worker") && slices.Contains([]byte{2, 3, 6, 7}, claimMask)
		if (err == nil) != (permitted && mode == 0) {
			t.Fatalf("role=%s claims=%v job edit=%d: %v", role, claims, mode, err)
		}
		if err != nil {
			return
		}
		decisions := object{"GOV-01": "verified"}
		if service {
			decisions["SEC-10"] = "verified"
		}
		if slices.Contains(v.required, "SEC-10") != service || !slices.Contains(v.required, "GOV-01") {
			t.Fatal("capability lost or invented")
		}
		report := object{"context": scope, "status": "passed", "complete": true, "packet": checkio.Sum([]byte("review")),
			"decisions": decisions, "workloads": object{}, "reverseTrace": object{}, "gaps": []any{}, "findings": []any{}, "missing": []any{}}
		edit := reportEdit % 12
		switch edit {
		case 1:
			scope["subject"] = checkio.Sum([]byte("different"))
		case 2:
			scope["target"] = "linux/arm64"
		case 3:
			scope["tags"] = "debug"
		case 4:
			scope["policy"] = subject
		case 5:
			decisions["GOV-01"] = "deviation"
		case 6:
			decisions["GOV-01"] = "inapplicable"
		case 7:
			delete(decisions, "GOV-01")
		case 8:
			report["complete"] = false
		case 9:
			report["findings"] = []string{"GOV-01"}
		case 10:
			report["missing"] = []string{"GOV-01"}
		case 11:
			scope["revision"] = strings.Repeat("b", 40)
		default: // Preserve clean report.
		}
		var d disposition
		err = m.configuration(encodeFixture(t, report), v, "demo.configuration", &d)
		accepted := err == nil && len(d.Findings) == 0 && len(d.Gaps) == 0
		if accepted != (edit == 0) || edit == 9 && len(d.Findings) != 1 || edit == 10 && len(d.Gaps) != 1 {
			t.Fatalf("report edit %d: %v %+v", edit, err, d)
		}
	})
}
