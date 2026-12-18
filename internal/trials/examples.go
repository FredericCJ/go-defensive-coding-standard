// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/records"
)

func (r *run) examples(ctx context.Context) {
	var scaffolding struct {
		Prelude    string
		Signatures map[string]string
	}
	if !r.fixture("examples", &scaffolding) {
		return
	}
	source := r.read(r.src, "docs/standard.md")
	parts := strings.Split(source, "\n## ")
	blocks := []string{scaffolding.Prelude}
	re := regexp.MustCompile("(?ms)^" + "```go\n(.*?)^```$")
	expected := strings.Fields("FMT NAM DOC API CTL ERR NUM DAT RES CON CTX INP SEC NET GOV MEM")
	seen := make(map[string]bool)
	for _, part := range parts[1:] {
		key, _, _ := strings.Cut(part, " ")
		for _, match := range re.FindAllStringSubmatch(part, -1) {
			if !r.verify(slices.Contains(expected, key) && !seen[key], "unexpected or duplicate chapter %q", key) {
				return
			}
			seen[key] = true
			excerpt := match[1]
			r.formatExcerpt(ctx, key, excerpt)
			if decl, ok := scaffolding.Signatures[key]; ok {
				excerpt = decl + " {\n" + excerpt + "}\n"
			}
			blocks = append(blocks, excerpt)
		}
	}
	r.verify(len(seen) == len(expected), "chapter examples missing: %v", seen)
	r.write("excerpts.go", strings.Join(blocks, "\n"))
	r.command(ctx, ".", "go", "build", "excerpts.go")
}

func (r *run) formatExcerpt(ctx context.Context, id, body string) {
	actual := r.expect(ctx, ".", invocation{input: body}, "gofmt")
	r.verify(actual == body, "%s: gofmt changed excerpt", id)
}

type excerpt struct {
	Code, Reject, Focus, Note string
	Context                   *string
}

type pair struct {
	Language, Gloss string
	Context         *string
	Bad, Good       excerpt
	Related         []string
}

type behavior struct {
	Contracts map[string][2]string
	Panics    map[string]string `json:"expected_panics"`
}

type directive struct {
	ID       string
	Profiles []string
}

func (r *run) directives() []directive {
	var register struct{ Directives []directive }
	r.record(json.Unmarshal([]byte(r.read(r.src, "docs/directives.json")), &register))
	r.verify(len(register.Directives) == 165, "unexpected directive count %d", len(register.Directives))
	return register.Directives
}

func (r *run) pairs() map[string]pair {
	all := make(map[string]pair)
	files, err := fs.Glob(r.src.FS(), "standard/illustrations/*.json")
	r.record(err)
	valid := regexp.MustCompile(`^[A-Z]{3}-[0-9]{2}$`)
	for _, name := range files {
		var chapter map[string]pair
		r.record(contract.Decode([]byte(r.read(r.src, name)), &chapter))
		for id, item := range chapter {
			_, present := all[id]
			if !r.verify(valid.MatchString(id) && !present, "duplicate or invalid illustration %q", id) {
				return nil
			}
			all[id] = item
		}
	}
	ids := r.directives()
	r.verify(len(ids) == len(all), "illustration count %d", len(all))
	for _, item := range ids {
		if _, ok := all[item.ID]; !r.verify(ok, "unillustrated %s", item.ID) {
			return nil
		}
	}
	return all
}

func (r *run) illustrations(ctx context.Context) {
	pairs := r.pairs()
	r.write("go.mod", "module handbook.local\n\ngo "+r.minor+".0\n")
	r.write("codec/codec.go", "package codec\nconst Size = 4\n")
	compiled, rejected, other := 0, 0, 0
	for _, id := range slices.Sorted(maps.Keys(pairs)) {
		item := pairs[id]
		for _, side := range []string{"bad", "good"} {
			ex := item.Bad
			if side == "good" {
				ex = item.Good
			}
			if err := records.Check(ctx, item.Language, ex.Code); err != nil {
				r.record(fmt.Errorf("%s %s: %w", id, side, err))
				return
			}
			if item.Language != "go" {
				other++
				continue
			}
			dir := strings.ToLower(id) + side
			code := ex.Code + "\n"
			header := "package demo\n"
			if item.Context != nil {
				header = *item.Context
			}
			if ex.Context != nil {
				header = *ex.Context
			}
			path := dir + "/example.go"
			r.write(path, header+code)
			if side == "good" {
				r.verify(ex.Reject == "", "expected positive example for %s", id)
				r.formatExcerpt(ctx, id, code)
			}
			if ex.Reject != "" {
				r.expect(ctx, dir, invocation{status: 1, want: ex.Reject}, "go", "build", ".")
				r.remove(path)
				rejected++
			} else {
				compiled++
			}
			if r.err != nil {
				return
			}
		}
	}
	r.verify(compiled == 236 && rejected == 2 && other == 92, "illustration counts %d/%d/%d", compiled, rejected, other)
	// Never execute the entire tree. Some negative examples demonstrate
	// unbounded blocking, races and privileged operations.
	r.command(ctx, ".", "go", "build", "./...")
	r.behaviors(ctx, pairs)
	r.report.Counts = map[string]int{"compiled": compiled, "rejected": rejected, "records": other, "contrasts": 52}
}

func (r *run) behaviors(ctx context.Context, pairs map[string]pair) {
	var demo behavior
	if !r.fixture("illustrations", &demo) || !r.verify(len(demo.Contracts) == 51 && len(demo.Panics) == 5, "unexpected contrast inventory") {
		return
	}
	for _, side := range []string{"bad", "good"} {
		dir := "err-06" + side
		r.write(dir+"/contract_test.go", `package demo
import "testing"
func TestContract(t *testing.T) {
 if validate(false) == nil { t.Fatal("failure incorrectly succeeded") }
 if validate(true) != nil { t.Fatal("typed nil escaped") }
}
`)
		spec := invocation{}
		if side == "bad" {
			spec = invocation{status: 1, want: "typed nil escaped"}
		}
		r.expect(ctx, dir, spec, "go", "test", "-count=1", "-timeout=10s", ".")
	}
	args := []string{"go", "test", "-timeout=10s", "-count=1"}
	for _, id := range slices.Sorted(maps.Keys(demo.Contracts)) {
		if !r.verify(pairs[id].Language == "go" && id != "ERR-06", "invalid behavioral probe %s", id) {
			return
		}
		for _, side := range []string{"bad", "good"} {
			pkg := strings.ToLower(id) + side
			r.write(pkg+"/behavior_test.go", demo.scaffold(id, side))
			args = append(args, "./"+pkg)
		}
	}
	r.command(ctx, ".", args...)
}

func (b behavior) scaffold(id, side string) string {
	probe := b.Contracts[id]
	test := "package demo\nimport \"testing\"\n"
	for _, name := range strings.Fields(probe[0]) {
		test += fmt.Sprintf("import %q\n", name)
	}
	assertion := fmt.Sprintf("if illustrationHolds() != %t { t.Fatal(\"wrong contract result\") }", side == "good")
	if message := b.Panics[id]; message != "" && side == "bad" {
		test += "import \"fmt\"\nimport \"strings\"\n"
		assertion = fmt.Sprintf(`defer func() {
   fault := recover()
   if !strings.Contains(fmt.Sprint(fault), %q) { t.Fatalf("unexpected panic result %%v",fault) }
  }()
  illustrationHolds()`, message)
	}
	return test + "func illustrationHolds() bool {\n" + probe[1] + "\n}\nfunc TestContrast(t *testing.T){\n" + assertion + "\n}\n"
}
