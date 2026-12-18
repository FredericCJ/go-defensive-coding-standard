// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func runSSH(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "ssh-keygen")
	cmd.Args = append(cmd.Args, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v (%s)", err, out)
	}
}

func testIdentity(t *testing.T, path string) string {
	t.Helper()
	runSSH(t, "-q", "-t", "ed25519", "-N", "", "-f", path)
	raw, err := os.ReadFile(filepath.Clean(path + ".pub"))
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 2 {
		t.Fatal("missing public key")
	}
	return strings.Join(fields[:2], " ")
}

func wireBytes(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func saveTest(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Clean(path), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func signTest(t *testing.T, path, key, namespace string, data []byte) {
	t.Helper()
	saveTest(t, path, data)
	if err := os.Remove(path + ".sig"); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	runSSH(t, "-Y", "sign", "-n", namespace, "-f", key, path)
}

func aggregateHome(t *testing.T) {
	t.Helper()
	home, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GDCS_HOME", home)
}

func TestReleaseMatrix(t *testing.T) {
	aggregateHome(t)
	keys := t.TempDir()
	reviewer, runner := filepath.Join(keys, "reviewer"), filepath.Join(keys, "runner")
	m := matrix{folder: t.TempDir(), policy: checkio.Sum([]byte("policy")), edition: "5.0.0-rc.1",
		now: time.Date(2026, 12, 17, 1, 0, 0, 0, time.UTC),
		trust: Trust{Owners: []string{"owner"}, Reviewers: map[string]string{"alice": testIdentity(t, reviewer)},
			Runners: map[string]string{"bob": testIdentity(t, runner)}}}
	revision := strings.Repeat("a", 40)
	jobs := object{"configuration": "bob", "execution": "bob", "review": "bob", "race": "bob", "integrity": "bob"}
	decisions := object{}
	rules, err := activeRules([]string{"baseline"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		decisions[r.ID] = "verified"
	}
	ids, err := coverage([]string{"state"})
	if err != nil || !slices.Contains(ids, "SEC-10") {
		t.Fatalf("uncovered state: %v", err)
	}
	var variants []object
	reports := map[string]object{}
	for _, arch := range []string{"amd64", "arm64"} {
		subject := checkio.Sum([]byte(arch))
		scope := object{"revision": revision, "subject": subject, "standard": m.edition, "policy": m.policy, "target": "linux/" + arch}
		scope["manifest"] = checkio.Sum([]byte("manifest"))
		scope["go"], scope["cgo"], scope["tags"] = "1.27.5", "1", ""
		scope["modules"] = object{".": "1.26.0"}
		scope["tools"] = object{"gdcs": checkio.Sum([]byte("tool"))}
		scope["inputs"] = object{"docs/directives.json": checkio.Sum([]byte("input"))}
		reports[arch] = object{"workloads": object{}, "reverseTrace": object{}, "context": scope, "decisions": decisions, "complete": true, "packet": checkio.Sum([]byte("packet")),
			"status": "passed", "missing": []string{}, "findings": []string{}, "gaps": []string{}}
		variants = append(variants, object{"id": arch, "role": "command", "target": scope["target"], "subject": subject,
			"environment": checkio.Sum([]byte("external manifest")), "configuration": checkio.Sum(wireBytes(t, scope)),
			"capabilities": []string{"state"}, "claims": []string{"integrity"}, "jobs": jobs})
	}
	plan := object{"version": 5, "standard": m.edition, "revision": revision, "policy": m.policy, "reviewer": "alice",
		"start": "2026-12-17T00:00:00Z", "expires": "2026-12-18T00:00:00Z", "variants": variants}
	writePlan := func() {
		raw := wireBytes(t, plan)
		m.digest = checkio.Sum(raw)
		signTest(t, filepath.Join(m.folder, "plan.json"), reviewer, "gdcs-plan", raw)
	}
	writePlan()
	statements := map[string]object{}
	signJob := func(key string) {
		signTest(t, filepath.Join(m.folder, key+".json"), runner, "gdcs-job", wireBytes(t, statements[key]))
	}
	for _, v := range variants {
		id := text(v["id"])
		for purpose := range jobs {
			key := id + "." + purpose
			proof := []byte("observation " + key)
			switch purpose {
			case "configuration":
				proof = wireBytes(t, reports[id])
			case "review":
				proof = wireBytes(t, object{"coverage": ids, "arguments": checkio.Sum([]byte("arguments")), "attempts": checkio.Sum([]byte("ledger"))})
			}
			saveTest(t, filepath.Join(m.folder, key+".proof"), proof)
			statements[key] = object{"plan": m.digest, "job": key, "subject": v["subject"], "target": v["target"], "environment": v["environment"],
				"observed": m.now.Format(time.RFC3339), "evidence": checkio.Sum(proof), "status": "passed", "reason": "observed"}
			signJob(key)
		}
	}
	run := func(prepare bool, want int) []byte {
		t.Helper()
		var buf bytes.Buffer
		got, runErr := m.evaluate(t.Context(), &buf, prepare)
		if got != want || got != 2 && runErr != nil {
			t.Fatalf("want %d, got %d, %v: %s", want, got, runErr, buf.String())
		}
		return buf.Bytes()
	}
	draft := run(true, 0)
	run(false, 2)
	signTest(t, filepath.Join(m.folder, "decision.json"), reviewer, "gdcs-release", draft)
	if !bytes.Equal(run(false, 0), draft) {
		t.Fatal("decision changed")
	}
	key := "arm64.execution"
	statements[key]["reason"] = "new run"
	signJob(key)
	run(true, 0)
	run(false, 2)
	statements[key]["subject"] = variants[0]["subject"]
	signJob(key)
	run(true, 2)
	statements[key]["subject"] = variants[1]["subject"]
	statements[key]["status"] = "failed"
	signJob(key)
	saveTest(t, filepath.Join(m.folder, "amd64.race.proof"), []byte("substitute"))
	var result disposition
	if err = json.Unmarshal(run(true, 1), &result); err != nil || len(result.Gaps) != 1 || len(result.Findings) != 1 {
		t.Fatalf("lost simultaneous failure and gap: %v", err)
	}
	if err = os.Remove(filepath.Join(m.folder, key+".json")); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(run(true, 2), &result); err != nil || len(result.Gaps) != 2 {
		t.Fatalf("missing execution was not reported: %v", err)
	}
	m.now = m.end
	if _, err = m.plan(t.Context()); err == nil {
		t.Fatal("accepted expired plan")
	}
	m.now = m.start
	plan["variants"] = []object{variants[0], variants[0]}
	writePlan()
	if _, err = m.plan(t.Context()); err == nil {
		t.Fatal("accepted duplicate configuration")
	}
}

func TestClaimRestrictions(t *testing.T) {
	aggregateHome(t)
	m := matrix{trust: Trust{Runners: map[string]string{"bob": "key"}}}
	hash := checkio.Sum([]byte("test"))
	jobs := object{"configuration": "bob", "execution": "bob", "review": "bob", "race-review": "bob", "readiness": "bob"}
	row := object{"id": "api", "role": "service", "subject": hash, "target": "linux/amd64", "environment": hash, "configuration": hash,
		"jobs": jobs, "capabilities": []any{"network-service"}, "claims": []any{"readiness"}}
	if _, err := m.variant(row); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"claims", "role", "capabilities", "jobs"} {
		before := row[field]
		switch field {
		case "claims":
			row[field] = []any{"attainment"}
			delete(jobs, "readiness")
			jobs["attainment"] = "bob"
		case "role":
			row[field] = "library"
		case "capabilities":
			row[field] = []any{"network-service", "unknown"}
		case "jobs":
			jobs["race"] = "bob"
		}
		if _, err := m.variant(row); err == nil {
			t.Errorf("accepted invalid %s", field)
		}
		row[field] = before
		delete(jobs, "attainment")
		jobs["readiness"] = "bob"
	}
}
