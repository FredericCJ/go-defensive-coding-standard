// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package reservations

import "testing"

func book(t *testing.T, d *desk, room string, n int) {
	t.Helper()
	if err := d.reserve(room, "science-fair", n); err != nil {
		t.Fatal(err)
	}
}

func TestLostReply(t *testing.T) {
	d := openDesk()
	book(t, d, "East", 4)
	book(t, d, "East", 4)
	if d.free["East"] != 0 {
		t.Fatal("retry changed stock")
	}
}
func TestRooms(t *testing.T) {
	d := openDesk()
	book(t, d, "East", 2)
	book(t, d, "West", 2)
	if d.free["West"] != 2 || d.free["East"] != 2 {
		t.Fatalf("wrong stock: %v", d.free)
	}
}
func TestChangedQuantity(t *testing.T) {
	d := openDesk()
	book(t, d, "West", 1)
	if err := d.reserve("West", "science-fair", 2); err == nil || d.free["West"] != 3 {
		t.Fatalf("conflicting request: %v, %v", err, d.free)
	}
}
func TestInsufficient(t *testing.T) {
	d := openDesk()
	if err := d.reserve("West", "science-fair", 5); err == nil {
		t.Fatal("accepted an impossible booking")
	}
	book(t, d, "West", 2)
	if d.free["West"] != 2 {
		t.Fatal("failed request changed stock")
	}
}
func TestExactReplay(t *testing.T) {
	d := openDesk()
	book(t, d, "East", 1)
	book(t, d, "East", 1)
	if d.free["East"] != 3 {
		t.Fatal("retry charged twice")
	}
}
