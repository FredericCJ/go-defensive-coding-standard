// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestBookDate(t *testing.T) {
	day, epoch, err := bookDate("2026-12-17T00:01:00+09:00\n")
	if err != nil || day != "17 December 2026" {
		t.Fatalf("cover date %q: %v", day, err)
	}
	utcDay, utcEpoch, err := bookDate("2026-12-16T15:01:00Z")
	if err != nil || utcDay != "16 December 2026" || utcEpoch != epoch || epoch == "" {
		t.Fatalf("UTC date %q, timestamps %q and %q: %v", utcDay, epoch, utcEpoch, err)
	}
	if _, _, err = bookDate("2026-12-16"); err == nil {
		t.Error("accepted a date without a time zone")
	}
}

func TestExcerpt(t *testing.T) {
	code := "func f() {\n\t/* x  \n\n\t */\n}"
	sample, err := syntax(nil).listing(example{Code: code, Focus: "1,3-4"}, "go", "Whitespace", "neutral")
	if err != nil {
		t.Fatal(err)
	}
	if len(sample.Rows) != 5 {
		t.Fatalf("bad line count %d", len(sample.Rows))
	}
	for i, row := range sample.Rows {
		if row.Number != i+1 || row.Marked != (i == 0 || i == 2 || i == 3) {
			t.Errorf("line %d: %+v", i, row)
		}
	}
	if len(sample.Rows[2].Tokens) != 0 || len(sample.Rows[3].Tokens) == 0 || sample.Rows[3].Tokens[0][0] != "comment" {
		t.Fatalf("lost multiline context %+v", sample.Rows)
	}
	for _, spec := range []string{"0", "-1", "2,", "3-1", "1,1", "2-4,4", "1-6", "1.5", "2, 3", "2026098777293242366235"} {
		if _, err = highlights(spec, 5); err == nil {
			t.Errorf("accepted %q", spec)
		}
	}
}

func TestArchivalTokens(t *testing.T) {
	const code = "go λ"
	key := fmt.Sprintf("%x", sha256.Sum256([]byte("Go\x00"+code)))
	styles := syntax{key: {"k2p3"}}
	if _, err := styles.replay("Go", code); err != nil {
		t.Fatal(err)
	}
	for _, broken := range []string{"k2p2", "k2p1", "k2p4", "z5", "p", "p0", ""} {
		styles[key] = []string{broken}
		if _, err := styles.replay("Go", code); err == nil {
			t.Errorf("accepted %q", broken)
		}
	}
}

func TestMarkup(t *testing.T) {
	code := "## Sample\n\n**Input**\n\n```go focus=2\n// x\nvar y = `#raw()`\n```\n"
	e := edition{book: &book{}}
	result, err := e.shortcodes(code, "untitled")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "{{< example 0 >}}") || len(e.Examples) != 1 || e.Examples[0].Caption != "Input" || len(e.Examples[0].Rows) != 2 || !e.Examples[0].Rows[1].Marked {
		t.Fatalf("lost listing metadata %q", result)
	}
	result, err = e.convert("docs/standard.md", "#let x = \"bad\"\n\n1. First\n2. Second\n\n"+code, "example")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`#text("#let x = \"bad\"")`, `#item("2.")`, `#sample(json(bytes(`} {
		if !strings.Contains(result, want) {
			t.Errorf("missing %s in %s", want, result)
		}
	}
	if _, err = e.shortcodes(strings.TrimSuffix(code, "```\n"), ""); err == nil {
		t.Error("accepted truncated fence")
	}
}

func TestLinks(t *testing.T) {
	src := fstest.MapFS{
		"public/index.html":         {Data: []byte(`<a href="chapter/#sec">Read</a>`)},
		"public/chapter/index.html": {Data: []byte(`<h1 id="sec">Section</h1>`)},
	}
	if err := checkLinks(src); err != nil {
		t.Fatal(err)
	}
	src["public/chapter/index.html"].Data = []byte("<h1>Section</h1>")
	if err := checkLinks(src); err == nil {
		t.Fatal("accepted missing anchor")
	}
}

func TestTabs(t *testing.T) {
	ex := listing{Rows: []line{{Tokens: []token{{"keyword", "var"}, {"plain", "\tα\t"}}}}}
	ex.expandTabs()
	if got := ex.Rows[0].Tokens[1][1]; got != "     α       " {
		t.Errorf("wrong stops %q", got)
	}
}

func FuzzHighlights(f *testing.F) {
	for _, spec := range []string{"1-4,8", "2,2", "1-0", "3,01", "5-98"} {
		f.Add(spec)
	}
	f.Fuzz(func(t *testing.T, spec string) {
		marked, err := highlights(spec, 8)
		if err != nil {
			return
		}
		if spec != "" && len(marked) == 0 {
			t.Fatalf("empty selection %s", spec)
		}
		for n := range marked {
			if n < 1 || n > 8 {
				t.Fatalf("out of range %d", n)
			}
		}
	})
}

func TestEditionLinks(t *testing.T) {
	e := edition{book: &book{Version: "4.0.0-rc.1", Path: "v4.0.0-rc.1"}}
	for _, example := range []struct{ from, src, want string }{
		{"README.md", "[Guide](docs/migration.md)", "[Guide](../migration/)"},
		{"docs/migration.md", "[Evidence](self-assessment.md#scope)", "[Evidence](../self-assessment/#scope)"},
		{"docs/migration.md", "[Guide](../README.md)", "[Guide](../adoption/)"},
		{"docs/migration.md", "[Data](directives.json)", "[Data](" + repo + "/blob/" + e.Path + "/docs/directives.json)"},
		{"docs/migration.md", "[From here](#scope)", "[From here](#scope)"},
	} {
		if got := e.links(example.from, example.src); got != example.want {
			t.Errorf("got %q want %q", got, example.want)
		}
	}
}

func TestResilienceLinks(t *testing.T) {
	e := edition{book: &book{Version: "5.0.0-rc.3", Path: "v5.0.0-rc.3"}}
	root := "https://fredericcj.github.io" + base + e.Path + "/"
	for _, tc := range []struct{ from, target, web, pdf string }{
		{"README.md", "docs/resilience.md", "../resilience/", root + "resilience/"},
		{"docs/resilience.md", "resilience-study.md#cut", "../resilience-study/#cut", root + "resilience-study/#cut"},
		{"docs/resilience-study.md", "mutation-study.md", "../mutation-study/", root + "mutation-study/"},
		{"docs/resilience-study.md", "#cut", "#cut", root + "resilience-study/#cut"},
		{"docs/resilience.md", "plan.example.json", "../assets/plan.example.json", root + "assets/plan.example.json"},
	} {
		src := "[Read](" + tc.target + ")"
		if got := e.links(tc.from, src); got != "[Read]("+tc.web+")" {
			t.Errorf("web link from %s became %s", tc.from, got)
		}
		got, err := e.convert(tc.from, src, "reference")
		if err != nil || !strings.Contains(got, "#link("+quote(tc.pdf)+")") {
			t.Errorf("print link from %s became %s with %v", tc.from, got, err)
		}
	}
}

func TestResilienceStudyEditions(t *testing.T) {
	src := fstest.MapFS{
		"docs/validation.md":     {Data: []byte("Intro\n\n## B01\n\nResult\n\n## Conclusions\n\nEnd")},
		"docs/security.md":       {},
		"docs/memory.md":         {},
		"docs/continuous.md":     {},
		"docs/mutation-study.md": {Data: []byte("B34 and B35")},
	}
	e := edition{book: &book{Version: "5.0.0-rc.2"}, src: src}
	old, err := e.validation()
	if err != nil || !strings.Contains(old, "B34 and B35") || strings.Contains(old, "Failure and recovery") {
		t.Fatalf("unexpected historical report: %v", err)
	}
	e.Version = "5.0.0-rc.3"
	if _, err = e.validation(); err == nil {
		t.Fatal("missing RC3 report accepted")
	}
	src["docs/resilience-study.md"] = &fstest.MapFile{Data: []byte("new observations")}
	current, err := e.validation()
	if err != nil {
		t.Fatal(err)
	}
	earlier := strings.Index(current, "B34 and B35")
	addition := strings.Index(current, "new observations")
	if earlier < 0 || earlier >= addition || addition >= strings.Index(current, "Conclusions") {
		t.Fatal("lost or reordered study in RC3")
	}
}

func TestBusinessObligations(t *testing.T) {
	for _, version := range []string{"4.0.0", "5.0.0-rc.2", "5.0.0-rc.3", "5.0.0-rc.4", "5.0.0"} {
		e := edition{book: &book{Version: version, Path: "v" + version}}
		required := version == "5.0.0-rc.4" || version == "5.0.0"
		if e.hasOperations() != required {
			t.Fatalf("wrong chapter inventory for %s", version)
		}
		if !required {
			continue
		}
		const target = "docs/operations.md"
		if got := e.destination("README.md", target, "../"); got != "../operations/" {
			t.Fatalf("web link: %s", got)
		}
		prefix := "https://fredericcj.github.io" + base + e.Path + "/"
		if got := e.destination("README.md", target, prefix); got != prefix+"operations/" {
			t.Fatalf("PDF link: %s", got)
		}
	}
}

func TestStableNavigation(t *testing.T) {
	const current = "v5.0.0"
	tags := priorEditions(current)
	for _, tag := range []string{"v5.0.0-rc.3", "v5.0.0-rc.2", "v4.0.0", "v4.0.0-rc.1", "v3.1.0", "v3.0.0", "v3.0.0-rc.2", "v3.0.0-rc.1", "v2.0.1", "v2.0.0"} {
		if !slices.Contains(tags, tag) {
			t.Errorf("missing archived edition %s", tag)
		}
	}
	if slices.Contains(tags, current) || !illustrated("v4.0.0-rc.1") || illustrated("v3.0.0") {
		t.Fatal("invalid archive selection")
	}
	const main = `<section class="hero"><a class="button" href="` + base + current + `/standard/">Read</a></section>`
	const list = `<nav id="editions"><a href="` + base + `v4.0.0-rc.1/standard/">v4.0.0-rc.1</a></nav>`
	for _, markup := range []string{main + list, main, list, main + list + list, main + strings.Replace(list, "v4.0.0-rc.1", "v3.1.0", 1), main + list + `<aside class="proof"></aside>`} {
		doc, err := page(fstest.MapFS{"home": {Data: []byte(markup)}}, "home")
		if err != nil {
			t.Fatal(err)
		}
		if err = checkHome(doc, current, []string{"v4.0.0-rc.1"}); (err == nil) != (markup == main+list) {
			t.Errorf("unexpected homepage result %q: %v", markup, err)
		}
	}
}
