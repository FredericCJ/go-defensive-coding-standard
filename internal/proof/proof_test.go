// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"encoding/json"
	"testing"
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
