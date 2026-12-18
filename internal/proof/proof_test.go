// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"encoding/json"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/novice"
)

func TestContrast(t *testing.T) {
	for _, pair := range []string{"rgb(118, 118, 118)|rgb(255, 255, 255)", "rgb(255, 255, 255)|rgb(0, 0, 0)"} {
		if err := contrast(pair); err != nil {
			t.Error(err)
		}
	}
	for _, pair := range []string{"rgb(119, 119, 119)|rgb(255, 255, 255)", "rgb(0, 0, 0)|rgba(255, 255, 255, 0.1)", "rgb(0, 0, 0)"} {
		if err := contrast(pair); err == nil {
			t.Errorf("accepted %s", pair)
		}
	}
}

func TestPrintedPair(t *testing.T) {
	item := novice.Case{
		ID: "H01", Rule: "SRC-01", Title: "An exercise", Mode: "review", Language: "text",
		Bad: "First\nWrong", Good: "First\nRight", Mistake: "Unclear", Fix: "Clear", Reason: "Read again",
	}
	const text = "H01 An exercise\nReview prompt · SRC-01\nMistake Record\n1 First\n2 Wrong\nUnclear\nCorrection Record\n1 First\n2 Right\nClear\nRead again"
	if got := printedPair(&item); got != compact(text) {
		t.Fatalf("incorrect printed text %q", got)
	}
}

func TestCover(t *testing.T) {
	var drawing pdfObject
	drawing.Stream.Data = []byte("/Alt(GigaGopher flexes)>>BDC 1 2 3 4 5 6 c f EMC")
	pdf := document{
		text:    []string{"Common Go\nMistakes Edition 5 MPL-2.0"},
		Pages:   []pdfPage{{Contents: []string{"1"}}},
		objects: map[string]pdfObject{"obj:1": drawing},
	}
	if err := pdf.cover("Common Go Mistakes", "5"); err != nil {
		t.Fatal(err)
	}
	if pdf.cover("Common Go Mistakes", "4") == nil || pdf.cover("Validation", "5") == nil {
		t.Error("accepted the wrong volume")
	}
	drawing.Stream.Data = []byte("/Alt(GigaGopher flexes)>>BDC EMC 1 2 3 4 5 6 c f")
	pdf.objects["obj:1"] = drawing
	if pdf.cover("Common Go Mistakes", "5") == nil {
		t.Error("accepted an empty mascot span")
	}
}

func TestHighlightBothBoxes(t *testing.T) {
	var ex example
	if err := json.Unmarshal([]byte(`{"tone":"good","rows":[{"marked":true},{"marked":false}]}`), &ex); err != nil {
		t.Fatal(err)
	}
	const green = "cs 0.83137256 0.9529412 0.90588236 scn 0 0 m "
	const full = green + "466.22833 0 l "
	const gutter = green + "27 0 l "
	if err := checkColors(ex, []byte(gutter+full)); err != nil {
		t.Fatal(err)
	}
	for _, paint := range []string{gutter, full, gutter + gutter + full, gutter + green + "450 0 l "} {
		if err := checkColors(ex, []byte(paint)); err == nil {
			t.Errorf("accepted %s", paint)
		}
	}
}
