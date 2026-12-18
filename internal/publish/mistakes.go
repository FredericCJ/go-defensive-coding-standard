// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/teaching"
)

type exercise struct {
	ID     string    `json:"id"`
	Rule   string    `json:"rule"`
	Title  string    `json:"title"`
	Method string    `json:"method"`
	Reason string    `json:"reason"`
	Pair   []listing `json:"pair"`
}

type unit struct {
	Key       string     `json:"key"`
	Title     string     `json:"title"`
	Exercises []exercise `json:"exercises"`
}

const lessonIntro = "Predict the failure before reading the correction. Each pair isolates one decision. The excerpts omit shared setup and tests. A behavior test observes a contract, a checker or parser test requires a specific diagnostic, and a review prompt needs human judgment. A passing correction addresses only the stated mistake."

// Mark the first divergence. If one side just removes a suffix, mark its
// last retained line so the reader can see where the two paths part.
func focus(code, other string) string {
	a, b := strings.Split(code, "\n"), strings.Split(other, "\n")
	for i, line := range a {
		if i >= len(b) || line != b[i] {
			return strconv.Itoa(i + 1)
		}
	}
	return strconv.Itoa(len(a))
}

func (e *edition) lessons() ([]unit, error) {
	var c teaching.Catalogue
	if err := readJSON(e.src, "docs/mistakes.json", &c); err != nil {
		return nil, err
	}
	if c.Edition != e.Version {
		return nil, errors.New("wrong teaching edition")
	}
	methods := map[string]string{"behavior": "Behavior test", "review": "Review prompt", "checker": "Checker test", "syntax": "Parser test"}
	groups := map[string][]exercise{}
	for _, item := range c.Cases {
		bad, err := e.styles.listing(example{Code: item.Bad, Note: item.Mistake, Focus: focus(item.Bad, item.Good)}, item.Language, "Mistake", "bad")
		if err != nil {
			return nil, err
		}
		good, err := e.styles.listing(example{Code: item.Good, Note: item.Fix, Focus: focus(item.Good, item.Bad)}, item.Language, "Correction", "good")
		if err != nil {
			return nil, err
		}
		key, _, _ := strings.Cut(item.Rule, "-")
		if item.Holdout {
			key = "Challenge"
		}
		groups[key] = append(groups[key], exercise{item.ID, item.Rule, item.Title, methods[item.Mode], item.Reason, []listing{bad, good}})
	}
	var result []unit
	for _, key := range e.order {
		result = append(result, unit{key, key + " · " + e.Chapters[key].Title, groups[key]})
	}
	return append(result, unit{"Challenge", "Challenge set", groups["Challenge"]}), nil
}

func (e *edition) practice() error {
	units, err := e.lessons()
	if err != nil {
		return err
	}
	index := []string{lessonIntro, "[Study results](../mutation-study/) · [Download the catalogue](../assets/mistakes.json) · [Classroom files and PDF](../downloads/)", "## Choose a chapter"}
	for _, u := range units {
		slug := "practice-" + strings.ToLower(u.Key)
		index = append(index, fmt.Sprintf("[%s](../%s/) · %d pairs", u.Title, slug, len(u.Exercises)))
		start := len(e.Examples)
		body := []string{"[All exercises](../mistakes/) · [Study results](../mutation-study/)"}
		for _, ex := range u.Exercises {
			body = append(body, fmt.Sprintf("## %s · %s {#%s}", ex.ID, ex.Title, strings.ToLower(ex.ID)),
				fmt.Sprintf("**%s** · [Read %s](../%s/)", ex.Method, ex.Rule, strings.ToLower(ex.Rule)))
			for _, box := range ex.Pair {
				body = append(body, fmt.Sprintf("{{< example %d >}}", len(e.Examples)))
				e.Examples = append(e.Examples, box)
			}
			body = append(body, ex.Reason)
		}
		if err = e.page(slug, u.Title, "Common Go mistakes", strings.Join(body, "\n\n"), nil); err != nil {
			return err
		}
		e.excerpts[slug] = e.Examples[start:]
	}
	return e.page("mistakes", "Common Go mistakes", "Practice", strings.Join(index, "\n\n"), nil)
}

func (e *edition) mistakesBook() (string, error) {
	units, err := e.lessons()
	if err != nil {
		return "", err
	}
	for _, u := range units {
		for _, ex := range u.Exercises {
			for i := range ex.Pair {
				ex.Pair[i].expandTabs()
			}
		}
	}
	data, err := json.Marshal(units)
	if err != nil {
		return "", err
	}
	if err = write(e.root, "build/lessons.json", data); err != nil {
		return "", err
	}
	return "#practice(" + quote(lessonIntro) + ")", nil
}

// Check every destination against the catalogue. The general link check
// alone cannot detect an exercise that points to a different, valid rule.
func (e *edition) auditPractice() error {
	units, err := e.lessons()
	if err != nil {
		return err
	}
	for _, u := range units {
		slug := "practice-" + strings.ToLower(u.Key)
		doc, err := load(e.root.FS(), e.Path+"/"+slug+"/")
		if err != nil {
			return err
		}
		headings := find(doc, "article h2")
		links := find(doc, "article p strong + a")
		if len(headings) != len(u.Exercises) || len(links) != len(headings) {
			return fmt.Errorf("%s: mismatched practice headings or links", slug)
		}
		for i, ex := range u.Exercises {
			id := strings.ToLower(ex.ID)
			if attr(headings[i], "id") != id || attr(links[i], "href") != "../"+strings.ToLower(ex.Rule)+"/" {
				return fmt.Errorf("wrong exercise link for %s", ex.ID)
			}
		}
	}
	return nil
}
