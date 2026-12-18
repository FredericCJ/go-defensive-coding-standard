// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/novice"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/teaching"
)

func numbered(code string) string {
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		lines[i] = strconv.Itoa(i+1) + line
	}
	return strings.Join(lines, "\n")
}

// Reconstruct the expected printed text from the source catalogue. The
// bookmark alone cannot tell us whether a numbered listing was clipped.
func printedPair(item *novice.Case) string {
	methods := map[string]string{
		"behavior": "Behavior test", "checker": "Checker test", "syntax": "Parser test", "review": "Review prompt",
	}
	lang := map[string]string{"go": "Go", "text": "Record"}[item.Language]
	return compact(item.ID + item.Title + methods[item.Mode] + "·" + item.Rule +
		"Mistake" + lang + numbered(item.Bad) + item.Mistake +
		"Correction" + lang + numbered(item.Good) + item.Fix + item.Reason)
}

// Return the first challenge page for the visual review gallery.
func (pdf *document) mistakes(data *model) (int, error) {
	raw, err := host.Read("docs/mistakes.json")
	if err != nil {
		return 0, err
	}
	var c teaching.Catalogue
	if err = contract.Decode(raw, &c); err != nil {
		return 0, err
	}
	if c.Edition != data.Version || len(data.Directives) != 165 || len(c.Cases) != len(data.Directives)+33 {
		return 0, errors.New("wrong edition or incomplete exercise catalogue")
	}
	pages := map[string]int{}
	for i, p := range pdf.Pages {
		for _, bookmark := range p.Outlines {
			key := compact(bookmark.Title)
			if _, seen := pages[key]; seen {
				return 0, fmt.Errorf("duplicate exercise bookmark %q", bookmark.Title)
			}
			pages[key] = i
		}
	}
	var firstChallenge int
	for i := range c.Cases {
		ex := &c.Cases[i]
		challenge := i >= len(data.Directives)
		var id string
		if challenge {
			id = fmt.Sprintf("H%02d", i-len(data.Directives)+1)
		} else {
			id = data.Directives[i].ID
		}
		if ex.ID != id || ex.Holdout != challenge {
			return 0, fmt.Errorf("missing exercise %s", id)
		}
		page := pages[compact(id+ex.Title)]
		if page < 1 || strings.Count(compact(pdf.text[page]), printedPair(ex)) != 1 {
			return 0, fmt.Errorf("missing or changed printed exercise %s on page %d", id, page+1)
		}
		if id == "H01" {
			firstChallenge = page + 1
		}
	}
	return firstChallenge, nil
}
