// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assignments

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func checkSchedule(t *testing.T, minutes, want []int) {
	t.Helper()
	got, err := schedule(t.Context(), minutes)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("schedule %v: got %v, %v, want %v", minutes, got, err, want)
	}
}
func TestSingleSlot(t *testing.T)  { checkSchedule(t, []int{15}, []int{1}) }
func TestOrder(t *testing.T)       { checkSchedule(t, []int{30, 15, 60}, []int{2, 1, 4}) }
func TestPartialSlot(t *testing.T) { checkSchedule(t, []int{16}, []int{2}) }
func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, err := schedule(ctx, []int{15})
	if got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v, %v", got, err)
	}
}
func TestAdmission(t *testing.T) {
	for _, durations := range [][]int{{12, 0}, {1441}, slices.Repeat([]int{15}, 33)} {
		if got, err := schedule(t.Context(), durations); err == nil || got != nil {
			t.Fatalf("unexpected admission: %v", got)
		}
	}
}
