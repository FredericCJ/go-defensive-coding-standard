// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package closurestudy exercises one in-memory payroll handoff. All rows
// belong to source payroll, generation 7, revision 1. Only the payee varies
// in the business key. Repeated components can be due to the same payee.
package closurestudy

import (
	"slices"
	"strings"
	"testing"
)

type component struct {
	payee byte
	units int
	note  string
}

// Each case supplies an independent roster and at most three 100-unit
// components. The sole mutation bypasses the per-payee reconciliation.
func handoff(roster string, known bool, rows []component, totalsOnly bool) ([]component, bool) {
	if !known || len(rows) != len(roster) || len(rows) > 3 {
		return nil, false
	}
	balance := make(map[byte]int)
	for i := range len(roster) {
		balance[roster[i]]++
	}
	total := 0
	for _, row := range rows {
		if row.units != 100 {
			return nil, false
		}
		total += row.units
		balance[row.payee]--
	}
	if total != len(roster)*100 {
		return nil, false
	}
	if !totalsOnly {
		for _, n := range balance {
			if n != 0 {
				return nil, false
			}
		}
	}
	return slices.Clone(rows), true
}

// A models an RC3 domain test. Check each beneficiary at the receiver.
// A count of instructions and the grand total would miss substitutions.
func correctPayment(roster string, paid []component) bool {
	for _, id := range []byte("ABC") {
		amount := 0
		for _, row := range paid {
			if row.payee == id {
				amount += row.units
			}
		}
		if amount != 100*strings.Count(roster, string(id)) {
			return false
		}
	}
	return len(paid) == len(roster)
}

// B adds a source-side comparison. Merge sorted copies so that missing
// and excess identities remain visible even when the handoff is withheld.
func differences(roster, received string) (string, string) {
	want, got := []byte(roster), []byte(received)
	slices.Sort(want)
	slices.Sort(got)
	var missing, excess []byte
	for len(want) > 0 && len(got) > 0 {
		switch {
		case want[0] < got[0]:
			missing = append(missing, want[0])
			want = want[1:]
		case got[0] < want[0]:
			excess = append(excess, got[0])
			got = got[1:]
		default:
			want, got = want[1:], got[1:]
		}
	}
	return string(missing) + string(want), string(excess) + string(got)
}

type batch struct {
	roster, received, note string
	known, permitted       bool
}

func TestPopulationClosure(t *testing.T) {
	// Independent oracle for the exact 27-word domain.
	permitted := []string{"ABC", "ACB", "BAC", "BCA", "CAB", "CBA"}
	var cases []batch
	for _, a := range []byte("ABC") {
		for _, b := range []byte("ABC") {
			for _, c := range []byte("ABC") {
				word := string([]byte{a, b, c})
				cases = append(cases, batch{"ABC", word, "", true, slices.Contains(permitted, word)})
			}
		}
	}
	triples := len(cases)
	cases = append(cases,
		batch{"", "", "", true, true},              // confirmed empty
		batch{"", "", "", false, false},            // absent roster
		batch{"ABB", "BAB", "", true, true},        // legitimate multiplicity
		batch{"ABC", "ABC", "updated", true, true}, // irrelevant edit
		batch{"ABC", "AB", "", true, false},        // truncated input
	)
	var valid, incorrect, caughtA, caughtB, extra int
	for i, tc := range cases {
		rows := make([]component, len(tc.received))
		for j := range rows {
			rows[j] = component{tc.received[j], 100, tc.note}
		}
		missing, excess := differences(tc.roster, tc.received)
		if i < triples && tc.permitted {
			valid++
		}
		// Both suites inspect exactly the same result. The repair restores
		// the guard on a fresh call with the original input.
		for _, arm := range []string{"control", "mutant", "repair"} {
			paid, final := handoff(tc.roster, tc.known, rows, arm == "mutant")
			if final && !slices.Equal(rows, paid) || !final && len(paid) != 0 {
				t.Fatalf("%s %+v: partial or altered delivery %v", arm, tc, paid)
			}
			a := final && (!tc.known || !correctPayment(tc.roster, paid)) || !final && tc.permitted
			mismatch := final && (!tc.known || missing != "" || excess != "")
			b := a || mismatch
			fault := arm == "mutant" && i < triples && !tc.permitted
			if final != (tc.permitted || fault) || a != fault || mismatch != fault {
				t.Fatalf("%s %+v: final=%t A=%t source mismatch=%t", arm, tc, final, a, mismatch)
			}
			if final && !tc.permitted {
				incorrect++
			}
			if a {
				caughtA++
			}
			if b {
				caughtB++
				if !a {
					extra++
				}
			}
			if fault && tc.received == "AAC" {
				if missing != "B" || excess != "A" {
					t.Fatalf("AAC: missing=%q excess=%q", missing, excess)
				}
				t.Logf("AAC: released %d units, missing payroll/7/%s/1, excess payroll/7/%s/1",
					len(paid)*100, missing, excess)
			}
		}
	}
	edges := len(cases) - triples
	t.Logf("X02-M1: triples=%d valid=%d incorrect=%d A=%d B=%d B-only=%d edges=%d",
		triples, valid, incorrect, caughtA, caughtB, extra, edges)
	if triples != 27 || valid != 6 || incorrect != 21 || caughtA != 21 || caughtB != 21 || extra != 0 || edges != 5 {
		t.Fatal("unexpected population trial counts")
	}
}
