// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package lineage

import (
	"bytes"
	_ "embed" // reviewed introductory prose and Markdown table template
	"fmt"
	"strings"
	"text/template"
)

//go:embed intro.md
var intro string

type introduction struct {
	Audit        report
	Source       map[string]string
	Gaps         []provision
	Fields       string
	Totals       []string
	Rows, Mapped int
}

func (s study) markdown(audit report) ([]byte, error) {
	view := introduction{Audit: audit, Source: s.Index.Sources[misra], Fields: strings.Join(audit.Fields, ", "), Rows: len(s.Index.Provisions)}
	for _, row := range s.Index.Provisions {
		if len(row.Directives) > 0 {
			view.Mapped++
		}
		if row.Disposition == "gap" {
			view.Gaps = append(view.Gaps, row)
		}
	}
	for _, name := range editions {
		n := audit.Counts[name]
		view.Totals = append(view.Totals, fmt.Sprintf("%s | %d | %d | %d | %d | %d | %d", name, n.Direct, n.Adapted, n.Boundary, n.Inapplicable, n.Gap, n.total()))
	}
	tpl, err := template.New("introduction").Option("missingkey=error").Parse(intro)
	if err != nil {
		return nil, err
	}
	var lead bytes.Buffer
	if err = tpl.Execute(&lead, view); err != nil {
		return nil, err
	}
	data := lead.Bytes()
	for _, item := range audit.Migration {
		level := item.Level
		if item.Previous != nil && *item.Previous != level {
			level = *item.Previous + " → " + level
		}
		data = fmt.Appendf(data, "%s | %s | %s | %s | %s\n", item.ID, item.Action, level, strings.Join(item.Profiles, ", "), join(item.Provisions))
	}
	for _, name := range editions {
		source := s.Index.Sources[name]
		data = fmt.Appendf(data, "\n## %s\n\n[%s](%s). %s\n\n", name, source["title"], source["url"], source["unit"])
		data = append(data, "Provision | Disposition | GDCS | Application rationale\n--- | --- | --- | ---\n"...)
		for _, row := range s.Index.Provisions {
			if row.Source != name {
				continue
			}
			data = fmt.Appendf(data, "%s | %s | %s | %s\n", row.ID, row.Disposition, join(row.Directives), row.Rationale)
		}
	}
	return data, nil
}

func join(ids []string) string {
	if len(ids) == 0 {
		return "—"
	}
	return strings.Join(ids, ", ")
}
