// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
)

type events struct {
	outcomes map[string]string
	messages map[string]string
}

func (r *run) raceTests(ctx context.Context, dir string, status int) events {
	log := r.expect(ctx, dir, invocation{status: status}, "go", "test", "-race", "-count=1", "-timeout=45s", "-json", "./...")
	result := events{outcomes: map[string]string{}, messages: map[string]string{}}
	if !r.verify(!strings.Contains(log, "DATA RACE") && !strings.Contains(log, "panic:"), "unexpected race or panic in %s", dir) {
		return result
	}
	for line := range strings.Lines(log) {
		var event struct{ Test, Action, Output string }
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			r.record(err)
			return result
		}
		if event.Test == "" {
			continue
		}
		result.messages[event.Test] += event.Output
		switch event.Action {
		case "pass", "fail", "skip":
			_, dup := result.outcomes[event.Test]
			r.verify(!dup, "duplicate test result %q", event.Test)
			result.outcomes[event.Test] = event.Action
		}
	}
	return result
}

func (r *run) formatted(ctx context.Context, dir string) {
	changes := r.command(ctx, dir, "gofmt1.26", "-l", ".")
	r.verify(changes == "", "fixture formatting differs: %s", changes)
}

func (r *run) mutations(ctx context.Context) {
	const dir = "contracts"
	var changes [][5]string
	if !r.fixture("mutations", &changes) || !r.verify(len(changes) == 17, "expected 17 contract mutations") {
		return
	}
	r.copyDir("tests/rc2/testdata", dir)
	r.formatted(ctx, dir)
	platform := r.command(ctx, dir, "go", "env", "GOOS", "GOARCH", "CGO_ENABLED")
	r.verify(platform == "linux\namd64\n1\n", "unsupported native target %q", platform)
	expected := map[string]string{"TestB25ConditionalEffects": "pass", "TestB28UnsupportedViews": "pass", "TestB29Cancellation": "pass", "TestB33Borrowers": "pass"}
	for _, change := range changes {
		expected["Test"+change[1]] = "pass"
	}
	clean := r.raceTests(ctx, dir, 0)
	if !r.verify(len(expected) == 21 && maps.Equal(clean.outcomes, expected), "unexpected native control results %v", clean.outcomes) {
		return
	}
	for _, change := range changes {
		r.mutate(dir+"/"+change[0]+".go", change[3], change[4])
		expected["Test"+change[1]] = "fail"
	}
	results := r.raceTests(ctx, dir, 1)
	r.verify(maps.Equal(results.outcomes, expected), "unexpected mutated outcomes %v", results.outcomes)
	for _, change := range changes {
		name := "Test" + change[1]
		r.verify(strings.Contains(results.messages[name], change[2]), "%s: expected %q in %q", name, change[2], results.messages[name])
	}
	r.report.Counts = map[string]int{"controls": len(expected), "rejections": len(changes)}
}
