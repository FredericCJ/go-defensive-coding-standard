// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package lineage

import (
	"testing"
)

func TestCanonicalPolicy(t *testing.T) {
	input := object{"z": []any{"letter:<a>,", "例", "🙂"}, "a": "x\"y"}
	for _, tc := range []struct {
		ascii bool
		want  string
	}{
		{true, `{"a": "x\"y", "z": ["letter:<a>,", "\u4f8b", "\ud83d\ude42"]}`},
		{false, `{"a": "x\"y", "z": ["letter:<a>,", "例", "🙂"]}`},
	} {
		encoded, err := canonical(input, tc.ascii)
		if err != nil || string(encoded) != tc.want {
			t.Errorf("canonical %s, %v", encoded, err)
		}
	}
}

func TestReceiptBindsRationaleAndEvidence(t *testing.T) {
	row := object{"id": "A", "evidence": "x", "revision": "1"}
	source := study{
		Index: index{Provisions: []provision{{Source: misra, ID: "test", Directives: []string{"A"}, Rationale: "synthetic"}}},
		Rules: []object{row},
	}
	before, err := source.reviewedDigest()
	if err != nil {
		t.Fatal(err)
	}
	row["revision"] = "2"
	if current, readErr := source.reviewedDigest(); readErr != nil || current != before {
		t.Fatal("revision alone changed the comparison")
	}
	row["evidence"] = "y"
	if current, readErr := source.reviewedDigest(); readErr != nil || current == before {
		t.Fatal("evidence change missed")
	}
	row["evidence"] = "x"
	source.Index.Provisions[0].Rationale = "different"
	if current, readErr := source.reviewedDigest(); readErr != nil || current == before {
		t.Fatal("rationale change missed")
	}
}

func TestFieldNames(t *testing.T) {
	for _, input := range []string{
		`{"sources":{},"provisions":[],"provisions":[] }`,
		`{"sources":{},"provisions":[{"ID":"x","source":"test","directives":[],"disposition":"gap","rationale":"example"}]}`,
		`{"sources":{},"provisions":[{"id":"x","source":"test","directives":null,"disposition":"gap","rationale":"example"}]}`,
	} {
		if _, err := decodeIndex([]byte(input)); err == nil {
			t.Fatalf("malformed input accepted: %s", input)
		}
	}
}

func TestPublishedInventory(t *testing.T) {
	t.Chdir("../..")
	if err := Generate(true); err != nil {
		t.Fatal(err)
	}
}
