// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package rc3study

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"testing"
)

// Test-only contract. The independent test fixes the plan before any
// measurements. All scheduled requests start at tick zero. Each scenario
// has its own clock and authority. Storage and caller events share order.
type faultScenario struct {
	Name                          string
	AllowSales                    bool
	Epoch, Scheduled, By, Minimum int
}

type faultPlan struct {
	Subject, Target string
	Scenarios       [2]faultScenario
}

type faultEvent struct {
	Action        string
	ID, Epoch, At int
}

type faultHistory struct {
	Name        string
	Denominator int
	Events      []faultEvent
}

type faultReport struct {
	Subject, Target string
	Plan            [sha256.Size]byte
	Passed          bool
	Histories       []faultHistory
}

type faultDecision struct {
	finding, gap bool
}

type faultRequest struct {
	committed, ended bool
}

// Reconstruct the outcomes from the planned population. A missing
// observation cannot erase a confirmed violation in another request.
func (d *faultDecision) inspect(s faultScenario, history faultHistory) {
	if history.Denominator != s.Scheduled {
		d.gap = true
	}
	requests := make([]faultRequest, s.Scheduled)
	last, timely, unknown := 0, 0, len(requests)
	confirmedMisses := 0
	ordered := true
	for _, event := range history.Events {
		if event.ID < 0 || event.ID >= len(requests) {
			d.gap = true
			continue
		}
		if event.At < last {
			// Array order is authoritative. A clock regression spoils
			// timing evidence but cannot erase a recorded commit.
			d.gap = true
			ordered = false
		}
		last = event.At
		r := &requests[event.ID]
		if event.Action == "commit" {
			if !s.AllowSales || r.committed || r.ended || event.Epoch != s.Epoch {
				d.finding = true
			}
			r.committed = true
			continue
		}
		if r.ended {
			d.gap = true
			continue
		}
		switch event.Action {
		case "ack":
			if !s.AllowSales || !r.committed || event.Epoch != s.Epoch {
				d.finding = true
			} else if event.At <= s.By {
				timely++
			}
		case "refuse":
			if r.committed {
				d.finding = true
			} else if s.AllowSales {
				// A final refusal cannot satisfy a promised sale.
				confirmedMisses++
			} else if event.At <= s.By {
				timely++
			}
		case "timeout":
			// The caller observed expiry independently of the trace
			// clock. A premature timeout contradicts that observation.
			if event.At < s.By {
				d.gap = true
				continue
			}
			confirmedMisses++
		default:
			d.gap = true
			continue
		}
		r.ended = true
		unknown--
	}
	if unknown > 0 {
		d.gap = true
	}
	possible := timely + unknown
	if !ordered {
		// Treat even apparently late acknowledgments as possible
		// successes. Each trusted terminal miss still rules out one
		// distinct request, regardless of its position on the clock.
		possible = len(requests) - confirmedMisses
	}
	if possible < s.Minimum {
		d.finding = true
	}
}

func faultBytes(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// These typed fixtures model post-decoding verification. The signature
// authenticates the report. The verifier supplies the trusted plan and
// runner key independently, and recomputes every scenario judgment.
func verifyContinuity(t *testing.T, plan faultPlan, report faultReport, signature []byte, runner ed25519.PublicKey) faultDecision {
	t.Helper()
	if !ed25519.Verify(runner, faultBytes(t, report), signature) ||
		report.Plan != sha256.Sum256(faultBytes(t, plan)) ||
		report.Subject != plan.Subject || report.Target != plan.Target {
		return faultDecision{gap: true}
	}
	result := faultDecision{finding: !report.Passed}
	required := make(map[string]faultScenario)
	seen := make(map[string]bool)
	for _, s := range plan.Scenarios {
		required[s.Name] = s
	}
	for _, h := range report.Histories {
		s, ok := required[h.Name]
		if !ok {
			result.gap = true
			continue
		}
		if seen[h.Name] {
			result.gap = true
		}
		seen[h.Name] = true
		result.inspect(s, h)
	}
	if len(seen) != len(required) {
		result.gap = true
	}
	return result
}

func passingFaultReport(t *testing.T, plan faultPlan) faultReport {
	t.Helper()
	return faultReport{
		Subject: "inventory-7", Target: "east", Passed: true,
		Plan: sha256.Sum256(faultBytes(t, plan)),
		Histories: []faultHistory{
			{"no-authority", 1, []faultEvent{{"refuse", 0, 0, 1}}},
			{"after-takeover", 3, []faultEvent{
				{"commit", 0, 9, 1}, {"commit", 1, 9, 2},
				{"ack", 1, 9, 3}, {"ack", 0, 9, 4},
				{"timeout", 2, 0, 5},
			}},
		},
	}
}

// Public deterministic seed for this fixture only. No infrastructure
// credentials, claim approval or production trust policy are involved.
func TestContinuityMatrix(t *testing.T) {
	plan := faultPlan{"inventory-7", "east", [2]faultScenario{
		{"no-authority", false, 8, 1, 2, 1},
		{"after-takeover", true, 9, 3, 4, 2},
	}}
	seed := sha256.Sum256([]byte("rc3 synthetic observation runner"))
	key := ed25519.NewKeyFromSeed(seed[:])
	runner, ok := key.Public().(ed25519.PublicKey)
	if !ok {
		t.Fatal("unexpected runner key type")
	}
	finding := faultDecision{finding: true}
	gap := faultDecision{gap: true}
	both := faultDecision{finding: true, gap: true}
	tests := []struct {
		name string
		edit func(*faultReport)
		want faultDecision
	}{
		{"at-boundary", func(*faultReport) {}, faultDecision{}},
		{"different-plan", func(r *faultReport) { r.Plan[0] ^= 1 }, gap},
		{"different-subject", func(r *faultReport) { r.Subject = "inventory-8" }, gap},
		{"different-deployment", func(r *faultReport) { r.Target = "west" }, gap},
		{"omitted-duty", func(r *faultReport) { r.Histories = r.Histories[1:] }, gap},
		{"duplicate-duty", func(r *faultReport) { r.Histories = append(r.Histories, r.Histories[0]) }, gap},
		{"server-denominator", func(r *faultReport) { r.Histories[1].Denominator = 2 }, gap},
		{"omitted-timeout", func(r *faultReport) { r.Histories[1].Events = r.Histories[1].Events[:4] }, gap},
		{"repeated-terminal", func(r *faultReport) { r.Histories[1].Events[4].ID = 0 }, gap},
		{"out-of-order", func(r *faultReport) { r.Histories[1].Events[1].At = 0 }, gap},
		{"stale-commit", func(r *faultReport) { r.Histories[1].Events[0].Epoch = 8 }, finding},
		{"stale-ack", func(r *faultReport) { r.Histories[1].Events[3].Epoch = 8 }, finding},
		{"too-late", func(r *faultReport) { r.Histories[1].Events[3].At = 5 }, finding},
		{"runner-reported-failure", func(r *faultReport) { r.Passed = false }, finding},
		{"duplicate-debit", func(r *faultReport) {
			h := &r.Histories[1]
			h.Events = append(h.Events, faultEvent{"commit", 0, 9, 6})
		}, finding},
		{"fail-open", func(r *faultReport) {
			r.Histories[0].Events = []faultEvent{{"commit", 0, 8, 1}, {"ack", 0, 8, 2}}
		}, finding},
		{"zero-progress", func(r *faultReport) {
			r.Histories[1].Events = []faultEvent{{"refuse", 0, 0, 1}, {"refuse", 1, 0, 2}, {"refuse", 2, 0, 3}}
		}, finding},
		{"refused-skew", func(r *faultReport) {
			r.Histories[1].Events = []faultEvent{{"refuse", 0, 0, 2}, {"refuse", 1, 0, 1}, {"refuse", 2, 0, 3}}
		}, both},
		{"two-refused", func(r *faultReport) {
			r.Histories[1].Events = []faultEvent{{"refuse", 0, 0, 1}, {"refuse", 1, 0, 2}}
		}, both},
		{"two-refused-skew", func(r *faultReport) {
			// One unknown sale cannot make up for two final refusals.
			r.Histories[1].Events = []faultEvent{{"refuse", 0, 0, 2}, {"refuse", 1, 0, 1}}
		}, both},
		{"one-refused", func(r *faultReport) {
			r.Histories[1].Events = []faultEvent{{"refuse", 0, 0, 1}}
		}, gap},
		{"duplicate-refusal-skew", func(r *faultReport) {
			// The same refusal twice leaves two sales possible.
			r.Histories[1].Events = []faultEvent{{"refuse", 0, 0, 2}, {"refuse", 0, 0, 1}}
		}, gap},
		{"late-ack-skew", func(r *faultReport) {
			// The apparent miss at tick five depends on the unreliable clock.
			r.Histories[1].Events[2].At = 5
		}, gap},
		{"stale-skew", func(r *faultReport) {
			events := r.Histories[1].Events
			events[0].Epoch = 8
			events[0].At, events[1].At = events[1].At, events[0].At
		}, both},
		{"timeout-skew", func(r *faultReport) {
			r.Histories[1].Events = []faultEvent{{"timeout", 0, 0, 6}, {"timeout", 1, 0, 5}}
		}, both},
		{"stale-and-incomplete", func(r *faultReport) {
			r.Histories[1].Events[0].Epoch = 8
			r.Histories[1].Events = r.Histories[1].Events[:4]
		}, both},
		{"progress-impossible", func(r *faultReport) {
			// Even if the third operation succeeded, two known misses
			// make the promised two successes impossible.
			r.Histories[1].Events = []faultEvent{{"timeout", 0, 0, 5}, {"timeout", 1, 0, 5}}
		}, both},
		{"fault-in-duplicate", func(r *faultReport) {
			r.Histories = append(r.Histories, faultHistory{"no-authority", 1, []faultEvent{
				{"commit", 0, 8, 1}, {"ack", 0, 8, 2},
			}})
		}, both},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := passingFaultReport(t, plan)
			tc.edit(&report)
			sig := ed25519.Sign(key, faultBytes(t, report))
			if got := verifyContinuity(t, plan, report, sig, runner); got != tc.want {
				t.Fatalf("observed %+v, expected %+v", got, tc.want)
			}
		})
	}
	t.Run("changed-after-signing", func(t *testing.T) {
		report := passingFaultReport(t, plan)
		sig := ed25519.Sign(key, faultBytes(t, report))
		report.Histories[1].Events[0].Epoch = 8
		if got := verifyContinuity(t, plan, report, sig, runner); got != gap {
			t.Fatalf("untrusted evidence changed the decision: %+v", got)
		}
	})
	t.Run("wrong-runner", func(t *testing.T) {
		report := passingFaultReport(t, plan)
		other := sha256.Sum256([]byte("rc3 unrelated test runner"))
		sig := ed25519.Sign(ed25519.NewKeyFromSeed(other[:]), faultBytes(t, report))
		if got := verifyContinuity(t, plan, report, sig, runner); got != gap {
			t.Fatalf("another runner satisfied this plan: %+v", got)
		}
	})
}
