// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package grades

import (
	"maps"
	"strings"
	"testing"
)

func TestValidBatch(t *testing.T) {
	book := map[string]int{"Lee": 80}
	if err := apply(book, []byte("Sam,0\n\"Noa,J\",100\n")); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(book, map[string]int{"Lee": 80, "Sam": 0, "Noa,J": 100}) {
		t.Fatalf("wrong grade book: %v", book)
	}
}

func requireRollback(t *testing.T, frame string) {
	t.Helper()
	book := map[string]int{"Lee": 0}
	before := maps.Clone(book)
	if err := apply(book, []byte(frame)); err == nil {
		t.Fatal("invalid batch succeeded")
	}
	if !maps.Equal(before, book) {
		t.Fatalf("failed import changed the book: %v", book)
	}
}

func TestRollback(t *testing.T)        { requireRollback(t, "Sam,82\nNoa,oops\n") }
func TestExistingZero(t *testing.T)    { requireRollback(t, "Lee,40\n") }
func TestRepeatedStudent(t *testing.T) { requireRollback(t, "Sam,0\nSam,30\n") }
func TestRange(t *testing.T)           { requireRollback(t, "Noa,101\n") }
func TestOversize(t *testing.T) {
	requireRollback(t, "Noa,72\n"+strings.Repeat("\n", maxFrame))
}
