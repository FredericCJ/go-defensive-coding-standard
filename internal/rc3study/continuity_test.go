// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package rc3study

import (
	"slices"
	"testing"
)

// During a partition each office has a single local writer and no access
// to its peer. A sale consumes one irrevocable right. The model assumes
// durable local counters and no replenishment until reconciliation.
type ticketOffice struct{ rights int }

func (o *ticketOffice) sell() bool {
	if o.rights <= 0 {
		return false
	}
	o.rights--
	return true
}

func TestPartitionRights(t *testing.T) {
	// Three tickets remain. We promised to serve the first request at
	// office zero and the first two at office one, then refuse safely.
	const requests = 6
	var oversold, stalled int
	for order := range 1 << requests {
		cached := [2]ticketOffice{{3}, {3}}
		shut := [2]ticketOffice{}
		split := [2]ticketOffice{{1}, {2}}
		var demand, sold [2]int
		var cachedSales, shutSales int
		for step := range requests {
			office := (order >> step) & 1
			demand[office]++
			if cached[office].sell() {
				cachedSales++
			}
			if shut[office].sell() {
				shutSales++
			}
			if split[office].sell() {
				sold[office]++
			}
			want := [2]int{min(1, demand[0]), min(2, demand[1])}
			if sold != want || sold[0]+sold[1]+split[0].rights+split[1].rights != 3 {
				t.Fatalf("order %06b step %d: sold %v, want %v with stock conserved", order, step, sold, want)
			}
		}
		if cachedSales > 3 {
			oversold++
		}
		if shutSales == 0 && sold[0]+sold[1] > 0 {
			stalled++
		}
	}
	// Both offices receive work in every order except the two extremes.
	if oversold != 62 || stalled != 64 {
		t.Fatalf("cached stock oversold in %d orders, blanket refusal stalled in %d", oversold, stalled)
	}
}

// Generations are assigned by a single authority. Transfer and commit
// serialize at the resource. A paused writer retains its old generation.
type transferLedger struct {
	current int
	effects []int
}

func (l *transferLedger) commit(generation int, enforceFence bool) {
	if enforceFence && generation != l.current {
		return
	}
	l.effects = append(l.effects, generation)
}

func TestResumedWriter(t *testing.T) {
	// Both writers passed a local ownership check before sending. Deliver
	// the old request on each side of the new owner's first effect.
	for _, delivery := range [][2]int{{1, 2}, {2, 1}} {
		for _, fenced := range []bool{false, true} {
			store := transferLedger{current: 1}
			store.commit(1, fenced)
			store.current = 2
			for _, generation := range delivery {
				store.commit(generation, fenced)
			}
			// Checking only the last effect hides a stale intermediate write.
			want := []int{1, 2}
			if !fenced {
				want = []int{1, delivery[0], delivery[1]}
			}
			if !slices.Equal(store.effects, want) {
				t.Fatalf("delivery %v fenced %t: effects %v, want %v", delivery, fenced, store.effects, want)
			}
		}
	}
}

// The independent caller schedules 100 eligible operations. Terminal
// observations use the original operation ID and its end-to-end deadline.
type callerOutcome struct {
	id       int
	admitted bool
	timely   bool
}

type serviceWindow struct {
	timely, missed, unknown int
}

func reconcileWindow(outcomes []callerOutcome) (serviceWindow, bool) {
	var seen [100]bool
	w := serviceWindow{unknown: len(seen)}
	for _, event := range outcomes {
		if event.id < 0 || event.id >= len(seen) || seen[event.id] || event.timely && !event.admitted {
			return serviceWindow{}, false
		}
		seen[event.id] = true
		w.unknown--
		if event.timely {
			w.timely++
		} else {
			w.missed++
		}
	}
	return w, true
}

func TestAvailabilityDenominator(t *testing.T) {
	// A 99% objective allows one miss. Two requests time out before
	// reaching the server. The caller observes both deadlines expire.
	var events [100]callerOutcome
	for id := range events {
		events[id] = callerOutcome{id: id, admitted: id < 98, timely: id < 98}
	}
	var admitted, successes int
	for _, event := range events {
		if event.admitted {
			admitted++
			if event.timely {
				successes++
			}
		}
	}
	if admitted != 98 || successes != admitted {
		t.Fatal("expected the server-only metric to report 98/98")
	}
	if got, ok := reconcileWindow(events[:]); !ok || got != (serviceWindow{timely: 98, missed: 2}) {
		t.Fatalf("caller lost confirmed timeouts: %+v", got)
	}
	if got, ok := reconcileWindow(events[:99]); !ok || got != (serviceWindow{timely: 98, missed: 1, unknown: 1}) {
		t.Fatalf("incomplete observation lost a miss or a gap: %+v", got)
	}
	events[99] = callerOutcome{id: 99, admitted: true, timely: true}
	if got, ok := reconcileWindow(events[:]); !ok || got != (serviceWindow{timely: 99, missed: 1}) {
		t.Fatalf("lost a valid success at the objective boundary: %+v", got)
	}
	events[99] = events[0]
	if _, ok := reconcileWindow(events[:]); ok {
		t.Fatal("duplicate logical operation concealed missing evidence")
	}
}
