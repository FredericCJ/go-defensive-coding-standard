// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/records"
)

func page(src fs.FS, name string) (*html.Node, error) {
	source, err := fs.ReadFile(src, name)
	if err != nil {
		return nil, err
	}
	return html.Parse(bytes.NewReader(source))
}

// All selectors below are fixed program literals, independent of the content.
func find(doc *html.Node, selector string) []*html.Node {
	return cascadia.QueryAll(doc, cascadia.MustCompile(selector))
}

func attr(n *html.Node, name string) string {
	for _, field := range n.Attr {
		if field.Key == name {
			return field.Val
		}
	}
	return ""
}

func content(n *html.Node) string {
	var parts fragments
	for child := range n.Descendants() {
		if child.Type == html.TextNode {
			parts.add(child.Data)
		}
	}
	return parts.String()
}

func labels(n *html.Node, selector string) []string {
	var found []string
	for _, node := range find(n, selector) {
		found = append(found, content(node))
	}
	return found
}

func matches(n *html.Node, selector, want string) bool {
	list := find(n, selector)
	return len(list) == 1 && content(list[0]) == want
}

func checkLinks(src fs.FS) error {
	targets := make(map[string]map[string]bool)
	links := make(map[string]string)
	err := fs.WalkDir(src, "public", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		address := base + strings.TrimSuffix(strings.TrimPrefix(name, "public/"), "index.html")
		targets[address] = make(map[string]bool)
		if !strings.HasSuffix(name, "/index.html") {
			return nil
		}
		doc, err := page(src, name)
		if err != nil {
			return err
		}
		for _, n := range find(doc, "[id]") {
			targets[address][attr(n, "id")] = true
		}
		origin := url.URL{Path: address}
		for _, n := range find(doc, "a[href], link[rel=stylesheet], script[src], img[src], source[srcset]") {
			raw := attr(n, "href") + attr(n, "src") + attr(n, "srcset")
			link, parseErr := origin.Parse(raw)
			if parseErr != nil {
				return parseErr
			}
			if link.Host != "" || link.Scheme != "" {
				continue
			}
			link.RawQuery = ""
			links[link.String()] = name
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, address := range slices.Sorted(maps.Keys(links)) {
		link, parseErr := url.Parse(address)
		if parseErr != nil {
			return parseErr
		}
		ids, ok := targets[link.Path]
		if !ok || (link.Fragment != "" && !ids[link.Fragment]) {
			return fmt.Errorf("%s: broken target %s", links[address], address)
		}
	}
	return nil
}

func load(src fs.FS, name string) (*html.Node, error) {
	doc, err := page(src, "public/"+name+"index.html")
	if err != nil {
		return nil, err
	}
	if len(find(doc, "h1")) != 1 {
		return nil, fmt.Errorf("%s requires one main heading", name)
	}
	previous := byte('0')
	for _, heading := range find(doc, "main h1, main h2, main h3, main h4, main h5, main h6") {
		level := heading.Data[1]
		if level > previous+1 || strings.TrimSpace(content(heading)) == "" {
			return nil, fmt.Errorf("%s: invalid heading %s", name, content(heading))
		}
		previous = level
	}
	return doc, nil
}

func checkBoxes(ctx context.Context, doc *html.Node, want []listing) error {
	boxes := find(doc, "figure.listing")
	if len(boxes) != len(want) || len(find(doc, "pre")) != len(want) {
		return fmt.Errorf("listing count %d, expected %d", len(boxes), len(want))
	}
	for i, box := range boxes {
		ex := want[i]
		if err := records.Check(ctx, ex.syntax, ex.source); err != nil {
			return fmt.Errorf("%s: %w", ex.Caption, err)
		}
		classes := strings.Fields(attr(box, "class"))
		if !slices.Contains(classes, ex.Tone) || !matches(box, "figcaption strong", ex.Caption) || !matches(box, "figcaption span", ex.Language) || (ex.Note != "" && !matches(box, "p", ex.Note)) {
			return fmt.Errorf("caption or annotation mismatch in %s", ex.Caption)
		}
		rows := find(box, "pre > code > .line")
		if len(rows) != len(ex.Rows) {
			return fmt.Errorf("%s: incorrect number of lines", ex.Caption)
		}
		var code []string
		for j, row := range rows {
			line := ex.Rows[j]
			marked := slices.Contains(strings.Fields(attr(row, "class")), "marked")
			var tokens []token
			for _, span := range find(row, ".source > span") {
				tokens = append(tokens, token{attr(span, "class"), content(span)})
			}
			source := labels(row, ".source")
			if len(source) != 1 || !matches(row, `.number[aria-hidden="true"]`, strconv.Itoa(j+1)) || marked != line.Marked || !slices.Equal(tokens, line.Tokens) {
				return fmt.Errorf("%s: listing changed on line %d", ex.Caption, j+1)
			}
			code = append(code, source[0])
		}
		if strings.Join(code, "\n") != ex.source {
			return fmt.Errorf("%s: changed source text", ex.Caption)
		}
	}
	return nil
}

func (e *edition) summary(table *html.Node, ids []string, catalogue bool) error {
	if !slices.Equal(labels(table, "thead th[scope=col]"), []string{"ID", "Directive", "Level", "Verification"}) {
		return fmt.Errorf("incorrect summary headings")
	}
	rows := find(table, "tbody tr")
	if len(rows) != len(ids) {
		return fmt.Errorf("incorrect summary size")
	}
	for i, row := range rows {
		key := ids[i]
		d := e.Rules[e.Position[key]]
		links := find(row, "th[scope=row] a")
		cells := find(row, "td")
		if len(links) != 1 || content(links[0]) != key || attr(links[0], "href") != "../"+strings.ToLower(key)+"/" || len(cells) != 3 || content(cells[1]) != d.Level || content(cells[2]) != d.Verification {
			return fmt.Errorf("%s: summary mismatch", key)
		}
		if catalogue {
			if !matches(cells[0], "a", d.Title) || !matches(cells[0], "small", d.Applicability) || attr(row, "data-id") != key || attr(row, "data-profile") != strings.Join(d.Profiles, " ") || attr(row, "data-level") != d.Level || attr(row, "data-method") != d.Verification {
				return fmt.Errorf("%s: catalogue mismatch", key)
			}
		} else if content(cells[0]) != d.Title {
			return fmt.Errorf("%s: title mismatch", key)
		}
	}
	return nil
}

func (e *edition) auditEntry(ctx context.Context, d *rule) error {
	doc, err := load(e.root.FS(), e.Path+"/"+strings.ToLower(d.ID)+"/")
	if err != nil {
		return err
	}
	if strings.HasPrefix(e.Version, "5.") {
		key, _, _ := strings.Cut(strings.ToLower(d.ID), "-")
		href := "../practice-" + key + "/#" + strings.ToLower(d.ID)
		if !matches(doc, `article a[href="`+href+`"]`, "Practice this directive") {
			return fmt.Errorf("incorrect practice link for %s", d.ID)
		}
	}
	var order []string
	for _, node := range find(doc, "article h2") {
		order = append(order, attr(node, "id"))
	}
	if !matches(doc, "h1", d.ID+" "+d.Title) || !matches(doc, ".requirement p", d.Requirement) || !slices.Contains(labels(doc, "article p"), d.Gloss) || !slices.Equal(order, []string{"requirement", "explanation", "examples", "verification", "references"}) {
		return fmt.Errorf("altered sections or normative content")
	}
	verification := d.Verification
	if !strings.EqualFold(verification, d.Analysis) {
		verification += " · " + d.Analysis
	}
	facts := []string{d.Level + " · " + d.Kind, verification, d.Scope + " · " + strings.Join(d.Profiles, ", "), d.Deviation, d.Applicability}
	if !slices.Equal(labels(doc, ".facts td"), facts) || !slices.Equal(labels(doc, ".risk td"), []string{d.Risk.Severity, d.Risk.Likelihood, d.Risk.Remediation}) {
		return fmt.Errorf("incorrect classification or risk")
	}
	return checkBoxes(ctx, doc, d.Examples)
}

// A stale candidate page still has working links. Check edition identity and
// each destination as well as checking files and anchors across the site.
func checkHome(home *html.Node, current string, previous []string) error {
	primary := find(home, ".hero a.button")
	if len(primary) != 1 || attr(primary[0], "href") != base+current+"/standard/" || len(find(home, ".proof")) != 0 {
		return fmt.Errorf("expected stable homepage for %s", current)
	}
	links := find(home, "#editions a")
	if len(links) != len(previous) {
		return fmt.Errorf("expected %d previous editions, found %d", len(previous), len(links))
	}
	for i, tag := range previous {
		if content(links[i]) != tag || attr(links[i], "href") != base+tag+"/standard/" {
			return fmt.Errorf("incorrect archive link for %s", tag)
		}
	}
	return nil
}

func (e *edition) audit(ctx context.Context) error {
	src := e.root.FS()
	catalogue, err := load(src, e.Path+"/directives/")
	if err != nil {
		return err
	}
	var ids []string
	for _, d := range e.Rules {
		ids = append(ids, d.ID)
		if err = e.auditEntry(ctx, d); err != nil {
			return fmt.Errorf("%s: %w", d.ID, err)
		}
	}
	entries := find(catalogue, "table.catalogue")
	if len(entries) != 1 {
		return fmt.Errorf("missing catalogue")
	}
	if err = e.summary(entries[0], ids, true); err != nil {
		return err
	}
	if err = checkBoxes(ctx, catalogue, nil); err != nil {
		return err
	}
	standard, err := load(src, e.Path+"/standard/")
	if err != nil {
		return err
	}
	tables := find(standard, "table.summary")
	if len(tables) != len(e.order) {
		return fmt.Errorf("incorrect chapter count")
	}
	for i, name := range e.order {
		ch := e.Chapters[name]
		if !matches(tables[i], "caption", name+" · "+ch.Title) {
			return fmt.Errorf("bad summary caption for %s", name)
		}
		if err = e.summary(tables[i], ch.IDs, false); err != nil {
			return err
		}
	}
	if !e.Preview {
		home, readErr := load(src, "")
		if readErr != nil {
			return readErr
		}
		if err = checkHome(home, e.Path, priorEditions(e.Path)); err != nil {
			return err
		}
		pos, ok := e.Position["CON-06"]
		if !ok {
			return fmt.Errorf("missing home example")
		}
		if err = checkBoxes(ctx, home, e.Rules[pos].Examples[1:]); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(e.excerpts)) {
		doc, readErr := load(src, e.Path+"/"+name+"/")
		if readErr != nil {
			return readErr
		}
		if err = checkBoxes(ctx, doc, e.excerpts[name]); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if strings.HasPrefix(e.Version, "5.") {
		if err = e.auditPractice(); err != nil {
			return err
		}
	}
	return e.coverage()
}

func (e *edition) coverage() error {
	var rows []string
	marked := 0
	for _, name := range e.order {
		ch := e.Chapters[name]
		goCount := 0
		for _, id := range ch.IDs {
			d := e.Rules[e.Position[id]]
			if d.Examples[0].syntax == "go" {
				goCount++
			}
			for _, ex := range d.Examples {
				for _, row := range ex.Rows {
					if row.Marked {
						marked++
					}
				}
			}
		}
		rows = append(rows, fmt.Sprintf("| %s · %s | %d | %d | %d |", name, ch.Title, len(ch.IDs), goCount, len(ch.IDs)-goCount))
	}
	count := len(e.Rules)
	rows = append(rows, fmt.Sprintf("| **Total** | %d | %d | %d |", count, e.Counts["go"], count-e.Counts["go"]))
	report := fmt.Sprintf(`<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# GDCS %s editorial coverage

Checked %d directives in %d chapters, %d worked examples with %d highlighted lines and %d additional excerpts including practice material.

Each entry matches the registered requirement, classification and risk ratings.
Chapter summaries and the searchable catalogue include every directive. The
audit compares syntax tokens, line numbers and emphasis against the source.
Each count below is a pair of examples.

| Chapter | Directives | Go pairs | Other pairs |
|---|---:|---:|---:|
%s

## Limits

Structural checks cover the data and configuration examples. The Docker
jobs exercise Go compilation and selected behavioral outcomes separately.
Illustrative review records cannot establish operational compliance.
`, e.Version, count, len(rows)-1, 2*count, marked, len(e.Examples), strings.Join(rows, "\n"))
	return write(e.root, "build/review/coverage.md", []byte(report))
}
