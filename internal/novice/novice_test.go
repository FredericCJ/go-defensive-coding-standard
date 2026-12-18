// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package novice

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
)

func TestStudentCorpus(t *testing.T) {
	data, err := os.ReadFile("testdata/exec.json")
	if err != nil {
		t.Fatal(err)
	}
	var pairs []Case
	if err = contract.Decode(data, &pairs); err != nil {
		t.Fatal(err)
	}
	if err = validate(pairs); err != nil {
		t.Fatal(err)
	}
	modes := map[string]int{}
	challenges := 0
	for _, c := range pairs {
		if c.Holdout {
			challenges++
		}
		modes[c.Mode]++
		if c.Mode != "behavior" {
			continue
		}
		for _, text := range []string{c.Good, c.Bad} {
			if _, err = source(c, text); err != nil {
				t.Fatalf("%s source: %v", c.ID, err)
			}
		}
	}
	if len(pairs) != 85 || challenges != 16 || modes["behavior"] != 73 || modes["checker"] != 10 || modes["syntax"] != 2 {
		t.Fatalf("unexpected B34 population: %d challenges, %v", challenges, modes)
	}
	if validate([]Case{pairs[0], pairs[0]}) == nil {
		t.Fatal("accepted a duplicated exercise")
	}
}

func TestContractWitness(t *testing.T) {
	const pkg = "lesson.local/p7_1"
	const id = "ERR-03"
	event := func(name, action, msg string) string {
		raw, err := json.Marshal(map[string]string{"Package": pkg, "Test": name, "Action": action, "Output": msg})
		if err != nil {
			t.Fatal(err)
		}
		return string(raw) + "\n"
	}
	begin := event(testName, "run", "")
	pass := event(testName, "pass", "") + event("", "pass", "")
	fail := event(testName, "fail", "") + event("", "fail", "")
	marker := event(testName, "output", "    answer_test.go:13: contract "+id+"\n")
	for _, tc := range []struct{ log, control, mutant string }{
		{begin + pass, "passed", "survived"},
		{begin + marker + fail, "false-positive", "killed"},
		{begin + fail, "inconclusive", "inconclusive"},
		{begin + marker, "inconclusive", "inconclusive"},
		{begin + marker + marker + fail, "inconclusive", "inconclusive"},
		{begin + strings.ReplaceAll(marker, id, "ERR-01") + fail, "inconclusive", "inconclusive"},
		{begin + event(testName, "skip", "") + pass, "inconclusive", "inconclusive"},
		{begin + marker + event(testName, "output", "panic: timeout") + fail, "inconclusive", "inconclusive"},
		{begin + marker + event(testName, "output", "WARNING: DATA RACE") + fail, "inconclusive", "inconclusive"},
	} {
		item := &arm{id: id}
		if err := events(tc.log, map[string]*arm{pkg: item}); err != nil {
			t.Fatal(err)
		}
		if item.data.status(false) != tc.control || item.data.status(true) != tc.mutant {
			t.Errorf("wrong B34 outcome %v", item.data)
		}
	}
	if events(begin, map[string]*arm{"wrong": {id: id}}) == nil {
		t.Error("accepted the wrong package")
	}
}

func TestDiagnosticWitness(t *testing.T) {
	c := Case{ID: "NUM-07", Rule: "NUM-07", Check: "NUM-07 implicit octal integer"}
	line := "/tmp/course/answer.go:3:15: " + c.Check + "\n"
	if !signature(c, line) || signature(c, line+line) || signature(c, strings.Replace(line, ":3:", ":4:", 1)) {
		t.Fatal("bad diagnostic identification")
	}
}
