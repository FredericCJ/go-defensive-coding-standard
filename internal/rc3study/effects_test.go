// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package rc3study

import (
	"slices"
	"testing"
)

// The provider serializes requests and retains its append-only journal for
// the entire exercise. Each row is an actual effect. Its position identifies
// the receipt, including when the caller lost the original response.
type payout struct {
	tenant, key, payee string
	cents              uint64
}

type payoutLog []payout

func (p *payoutLog) submit(order payout, comparePayload bool) (receipt int, conflict bool) {
	for i, row := range *p {
		if row.tenant == order.tenant && row.key == order.key {
			if comparePayload && row != order {
				return 0, true
			}
			return i + 1, false
		}
	}
	*p = append(*p, order)
	return len(*p), false
}

// The connection breaks before a response in both histories. A stale
// replica returns an empty result even if the authority already committed.
// A negative answer is conclusive here only after the attempt has ended
// and the authoritative journal includes every possible effect.
func payoutStatus(view payoutLog, order payout, definitive bool) string {
	if slices.Contains(view, order) {
		return "committed"
	}
	if definitive {
		return "absent"
	}
	return "unknown"
}

func TestRC3CommitUncertainty(t *testing.T) {
	order := payout{"east", "refund-7", "Alice", 1200}
	for _, committed := range []bool{false, true} {
		var authority payoutLog
		replica := slices.Clone(authority)
		want := "absent"
		if committed {
			authority = append(authority, order)
			want = "committed"
		}
		premature := payoutStatus(replica, order, true)
		if premature != "absent" {
			t.Fatalf("unexpected early decision %q with commit=%t", premature, committed)
		}
		if payoutStatus(replica, order, false) != "unknown" || payoutStatus(authority, order, true) != want {
			t.Fatalf("failed to reconcile lost response with commit=%t", committed)
		}
	}
}

func TestRC3RequestIdentity(t *testing.T) {
	order := payout{"east", "refund-7", "Alice", 1200}
	changed := order
	changed.payee = "Bob"
	other := order
	other.tenant = "west"
	for _, comparePayload := range []bool{false, true} {
		var log payoutLog
		for _, request := range []payout{order, order} {
			if receipt, conflict := log.submit(request, comparePayload); receipt != 1 || conflict {
				t.Fatal("exact replay changed the receipt")
			}
		}
		receipt, conflict := log.submit(changed, comparePayload)
		if comparePayload {
			if receipt != 0 || !conflict {
				t.Fatal("changed payee accepted")
			}
		} else if receipt != 1 || conflict {
			t.Fatal("key-only lookup failed to reproduce the false success")
		}
		if id, rejected := log.submit(other, comparePayload); id != 2 || rejected {
			t.Fatal("operation key leaked across tenants")
		}
		if !slices.Equal(log, payoutLog{order, other}) {
			t.Fatalf("unexpected payout history %v", log)
		}
	}
}

func TestRC3ProviderReplay(t *testing.T) {
	// A durable outbox contains one refund. A restart discards all local
	// knowledge except that intent and any recorded provider receipt.
	intent := payout{"east", "refund-7", "Alice", 1200}
	retry := intent
	retry.key = "refund-7-attempt-2"
	for _, cut := range []string{"before-send", "after-acceptance", "after-receipt"} {
		for _, stableKey := range []bool{false, true} {
			var provider payoutLog
			var recorded int
			if cut != "before-send" {
				id, conflict := provider.submit(intent, true)
				if conflict || id != 1 {
					t.Fatal("initial dispatch failed")
				}
				if cut == "after-receipt" {
					recorded = id
				}
			}
			// Restart. Only the key selection differs between the two arms.
			if recorded == 0 {
				request := intent
				if !stableKey {
					request = retry
				}
				id, conflict := provider.submit(request, true)
				if conflict {
					t.Fatal("provider rejected replay")
				}
				recorded = id
			}
			want := payoutLog{intent}
			if !stableKey && cut == "before-send" {
				want = payoutLog{retry}
			}
			if !stableKey && cut == "after-acceptance" {
				want = payoutLog{intent, retry}
			}
			if !slices.Equal(provider, want) || recorded != len(want) {
				t.Fatalf("%s stable=%t history=%v receipt=%d", cut, stableKey, provider, recorded)
			}
		}
	}
}

// Workers receive independent jobs from one ordered partition. The broker
// resumes at the successor of the persisted inclusive checkpoint. Each
// completed offset is also a durable, unique sink receipt.
func restartPartition(completed []int, highestOnly bool) (int, []int) {
	effects := slices.Clone(completed)
	checkpoint := 0
	if highestOnly {
		for _, offset := range completed {
			checkpoint = max(checkpoint, offset)
		}
	} else {
		for slices.Contains(effects, checkpoint+1) {
			checkpoint++
		}
	}
	for offset := checkpoint + 1; offset <= 3; offset++ {
		if !slices.Contains(effects, offset) {
			effects = append(effects, offset)
		}
	}
	return checkpoint, effects
}

func TestRC3CheckpointGap(t *testing.T) {
	orders := [][3]int{
		{1, 2, 3}, {1, 3, 2}, {2, 1, 3},
		{2, 3, 1}, {3, 1, 2}, {3, 2, 1},
	}
	losses := 0
	for _, order := range orders {
		for cut := 0; cut <= len(order); cut++ {
			before := order[:cut]
			bad, lost := restartPartition(before, true)
			good, safe := restartPartition(before, false)
			// Oracle: each of the three admitted jobs must have one effect.
			for _, offset := range order {
				if !slices.Contains(safe, offset) || len(safe) != len(order) {
					t.Fatalf("failed recovery from %v at %d: %v", before, good, safe)
				}
			}
			if bad > cut {
				losses++
				if len(lost) >= len(order) || good >= cut {
					t.Fatalf("missing checkpoint gap for %v at %d: %v", before, bad, lost)
				}
			} else if !slices.Equal(lost, safe) {
				t.Fatalf("unexpected loss for contiguous completion %v", before)
			}
		}
	}
	if losses != 8 {
		t.Fatalf("observed %d lost-work histories in 24 schedules", losses)
	}
}
