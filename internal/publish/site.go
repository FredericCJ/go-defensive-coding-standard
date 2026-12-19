// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

type edition struct {
	*book
	root      *os.Root
	src       fs.FS
	hugo      string
	oldLayout bool
	styles    syntax
	excerpts  map[string][]listing
}

func prepare(root *os.Root, src fs.FS, archive bool) (*edition, error) {
	b, err := register(src)
	if err != nil {
		return nil, err
	}
	e := &edition{book: b, root: root, src: src, hugo: hugoDir, excerpts: make(map[string][]listing)}
	if archive {
		e.hugo = "build/legacy-hugo"
		e.oldLayout = !illustrated(b.Path)
		if b.Path == "v3.1.0" {
			if err = readJSON(root.FS(), "publishing/v3.1.0-spans.json", &e.styles); err != nil {
				return nil, err
			}
		}
	}
	if !e.oldLayout {
		if err = b.illustrate(src, e.styles); err != nil {
			return nil, err
		}
	}
	if err = root.RemoveAll(e.hugo); err != nil {
		return nil, err
	}
	if err = e.pages(); err != nil {
		return nil, err
	}
	if !b.Preview && (!archive || b.Path == "v4.0.0") {
		tags, marshalErr := json.Marshal(priorEditions(b.Path))
		if marshalErr != nil {
			return nil, marshalErr
		}
		if err = write(root, e.hugo+"/data/editions.json", tags); err != nil {
			return nil, err
		}
	}
	data, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	if err = write(root, e.hugo+"/data/rules.json", data); err != nil {
		return nil, err
	}
	return e, nil
}

// Keep review inputs available even before a candidate tag exists.
func companionFiles() []string {
	return []string{"mistakes.json", "changes-v5.json", "plan.example.json", "example-checks.json", "project.example.json", "project.schema.json", "evidence.schema.json", "directives.json", "schema.json", "rules.csv"}
}

func (e *edition) assets() error {
	if err := copyTree(e.root, e.src, "site/layouts", e.hugo+"/layouts"); err != nil {
		return err
	}
	if err := copyFile(e.root, e.src, "site/hugo.toml", e.hugo+"/hugo.toml"); err != nil {
		return err
	}
	dest := e.hugo + "/static"
	if !e.oldLayout {
		dest += "/" + e.Path + "/assets"
		var lock map[string]family
		if err := readJSON(e.src, "publishing/fonts.json", &lock); err != nil {
			return err
		}
		for _, f := range lock {
			for name, digest := range f.Files {
				if path.Ext(name) == ".woff2" || path.Ext(name) == ".md" {
					data, err := e.root.ReadFile(fontDir + "/" + name)
					if err != nil {
						return err
					}
					if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
						return fmt.Errorf("unexpected digest for %s", name)
					}
					if err = write(e.root, dest+"/"+name, data); err != nil {
						return err
					}
				}
			}
		}
	}
	if strings.HasPrefix(e.Version, "5.") {
		for _, name := range companionFiles() {
			if err := copyFile(e.root, e.src, "docs/"+name, dest+"/"+name); err != nil {
				return err
			}
		}
	}
	if err := copyTree(e.root, e.src, "site/static", dest); err != nil {
		return err
	}
	if e.Version != "2.0.0" {
		for _, name := range []string{"gigagopher.png", "gigagopher.webp"} {
			if err := copyFile(e.root, e.src, "assets/gigagopher/"+name, dest+"/"+name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *edition) render(ctx context.Context, destination string) error {
	if err := e.assets(); err != nil {
		return err
	}
	if err := e.root.RemoveAll(destination); err != nil {
		return err
	}
	abs, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	run, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	hugo := exec.CommandContext(run, "hugo", "--panicOnWarning")
	hugo.Args = append(hugo.Args, "--source", e.hugo, "--destination", abs)
	hugo.Stdout = os.Stdout
	hugo.Stderr = os.Stderr
	return hugo.Run()
}

func (e *edition) publish(ctx context.Context) error {
	if err := e.render(ctx, "public"); err != nil {
		return err
	}
	if err := e.archives(ctx); err != nil {
		return err
	}
	if err := e.audit(ctx); err != nil {
		return err
	}
	return checkLinks(e.root.FS())
}

func (e *edition) page(name, title, group, body string, meta map[string]any) error {
	if meta == nil {
		meta = make(map[string]any)
	}
	meta["title"] = title
	meta["group"] = group
	front, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	if !e.oldLayout && body != "" {
		start := len(e.Examples)
		body, err = e.shortcodes(body, title)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		e.excerpts[name] = e.Examples[start:]
	}
	dest := e.hugo + "/content/" + e.Path + "/" + name + ".md"
	return write(e.root, dest, []byte(string(front)+"\n\n"+body+"\n"))
}

func markdown(source []byte) ast.Node {
	parser := goldmark.New(goldmark.WithExtensions(extension.Table)).Parser()
	return parser.Parse(text.NewReader(source))
}

func fragment(block *ast.FencedCodeBlock, src []byte) (string, string, error) {
	if block.Info == nil {
		return "", "", fmt.Errorf("missing fence language")
	}
	return string(block.Info.Value(src)), string(block.Lines().Value(src)), nil
}

// Replace parsed code fences only, preserving Markdown around each excerpt.
func (e *edition) shortcodes(source, title string) (string, error) {
	src := []byte(source)
	doc := markdown(src)
	var out fragments
	pos, caption := 0, title
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		if _, ok := node.(*ast.Heading); ok {
			caption = strings.TrimSpace(string(node.Lines().Value(src)))
		}
		fence, ok := node.(*ast.FencedCodeBlock)
		if !ok {
			continue
		}
		spec, code, err := fragment(fence, src)
		if err != nil {
			return "", err
		}
		start := bytes.LastIndexByte(src[:fence.Info.Segment.Start], '\n') + 1
		next := start + bytes.IndexByte(src[start:], '\n') + 1
		if next <= start || !bytes.HasPrefix(src[next:], []byte(code)) {
			return "", fmt.Errorf("unsupported indented fence")
		}
		last := next + len(code)
		if last >= len(src) || !bytes.HasPrefix(src[last:], []byte("```")) {
			return "", fmt.Errorf("unclosed fence")
		}
		end := strings.IndexByte(source[last:], '\n') + last + 1
		if end == last {
			end = len(src)
		}
		if start >= pos+2 && source[start-2:start] == "\n\n" {
			lead := strings.LastIndexByte(source[:start-2], '\n') + 1
			label := source[lead : start-2]
			if lead >= pos && len(label) > 4 && strings.HasPrefix(label, "**") && strings.HasSuffix(label, "**") {
				caption = label[2 : len(label)-2]
				out.add(source[pos:lead])
				pos = start - 1
			}
		}
		ex, err := e.styles.fence(spec, code, caption)
		if err != nil {
			return "", err
		}
		out.add(source[pos:start])
		out.add(fmt.Sprintf("{{< example %d >}}\n", len(e.Examples)))
		e.Examples = append(e.Examples, ex)
		pos = end
	}
	out.add(source[pos:])
	return out.String(), nil
}

// RC2 is a frozen v5 publication. Its tagged sources predate both chapters.
func (e *edition) hasResilience() bool {
	return strings.HasPrefix(e.Version, "5.") && e.Version != "5.0.0-rc.2" && e.Version != "5.0.0-rc.1"
}

func (e *edition) hasOperations() bool {
	return e.hasResilience() && e.Version != "5.0.0-rc.3"
}

// Keep web and PDF references inside the selected edition. For source files,
// preserve the path in the tagged tree relative to the Markdown file.
func (e *edition) destination(origin, raw, prefix string) string {
	target, err := url.Parse(raw)
	if err != nil || target.IsAbs() || target.Host != "" || strings.HasPrefix(target.Path, "/") {
		return raw
	}
	var local string
	if target.Path == "" {
		if prefix == "../" || target.Fragment == "" {
			return raw
		}
		local = origin
	} else {
		local = path.Join(path.Dir(origin), target.Path)
	}
	if !fs.ValidPath(local) {
		return raw
	}
	pages := map[string]string{
		"README.md": "adoption", "CHANGELOG.md": "changes", "docs/standard.md": "standard",
		"docs/mutation-study.md": "mutation-study", "docs/validation.md": "experiments", "docs/memory.md": "memory", "docs/continuous.md": "continuous",
		"docs/security.md": "security", "docs/lineage.md": "lineage", "docs/conformity.md": "conformity",
		"docs/assurance.md": "assurance", "docs/aggregation.md": "aggregation", "docs/migration.md": "migration", "docs/self-assessment.md": "self-assessment",
		"docs/migration-study.md": "migration-study", "docs/fixture-review.md": "fixtures",
	}
	if e.hasResilience() {
		pages["docs/resilience.md"] = "resilience"
		pages["docs/resilience-study.md"] = "resilience-study"
	}
	if e.hasOperations() {
		pages["docs/operations.md"] = "operations"
	}
	if slug, ok := pages[local]; ok {
		target.Path = slug + "/"
	} else if strings.HasPrefix(e.Version, "5.") && path.Dir(local) == "docs" && slices.Contains(companionFiles(), path.Base(local)) {
		target.Path = "assets/" + path.Base(local)
	} else {
		target.Path = local
		prefix = repo + "/blob/" + e.Path + "/"
	}
	return prefix + target.String()
}

func (e *edition) links(origin, source string) string {
	return regexp.MustCompile(`\]\([^)]+\)`).ReplaceAllStringFunc(source, func(match string) string {
		return "](" + e.destination(origin, match[2:len(match)-1], "../") + ")"
	})
}

func (e *edition) source(name string) (string, error) {
	raw, err := fs.ReadFile(e.src, name)
	if err != nil {
		return "", err
	}
	s := regexp.MustCompile(`(?s)<p align="center">.*?</p>|<!--.*?-->`).ReplaceAllString(string(raw), "")
	s = regexp.MustCompile(`^# .+?\n`).ReplaceAllString(strings.TrimSpace(s), "")
	if strings.HasPrefix(e.Version, "4.") || strings.HasPrefix(e.Version, "5.") {
		s = e.links(name, s)
		return strings.ReplaceAll(s, "https://fredericcj.github.io"+base+e.Path+"/", "../"), nil
	}
	if !e.oldLayout {
		s = strings.ReplaceAll(s, "https://fredericcj.github.io"+base+e.Path+"/", "../")
		s = regexp.MustCompile(`\]\(docs/(continuous|memory|conformity|security|lineage)\.md\)`).ReplaceAllString(s, `](../$1/)`)
	}
	s = regexp.MustCompile(`\]\([^)]+\)`).ReplaceAllStringFunc(s, func(match string) string {
		target := match[2:]
		if strings.HasPrefix(target, "#") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "http://") || (!e.oldLayout && strings.HasPrefix(target, "../")) {
			return match
		}
		return "](" + repo + "/blob/" + e.Path + "/" + target
	})
	return s, nil
}

func (e *edition) guide() (string, error) {
	raw, err := fs.ReadFile(e.src, "docs/standard.md")
	if err != nil {
		return "", err
	}
	preface, _, ok := strings.Cut(string(raw), "\n## SRC ·")
	start := strings.Index(preface, "## How to use")
	if !ok || start < 0 {
		return "", fmt.Errorf("missing guide or first chapter")
	}
	return strings.ReplaceAll(preface[start:], "This release candidate", "This edition"), nil
}

func (e *edition) intro() (string, error) {
	if e.oldLayout {
		return e.legacyIntro()
	}
	guide, err := e.guide()
	if err != nil {
		return "", err
	}
	var intro fragments
	if e.hasResilience() {
		guide = e.links("docs/standard.md", guide)
	}
	if strings.HasPrefix(e.Version, "5.") {
		guide = strings.ReplaceAll(guide, "https://fredericcj.github.io"+base+e.Path+"/", "../")
	}
	intro.add(guide)
	intro.add(`
## Reading an entry

The requirement sets the obligation. Each worked pair illustrates a specific decision.
Read the marked lines with the notes below them. An excerpt may omit surrounding declarations.
The examples use invented inputs and review records. A test link indicates related work and
does not establish coverage. Risk and remediation estimates support planning.

`)
	for _, name := range e.order {
		ch := e.Chapters[name]
		intro.add("## " + name + " · " + ch.Title + "\n\n" + ch.Introduction + "\n\n")
		intro.add("{{< synopsis \"" + name + "\" >}}\n\n" + ch.Example + "\n\n")
	}
	return intro.String(), nil
}

func (e *edition) downloads() string {
	tag := e.Path
	baseURL := repo + "/releases/download/" + tag
	prefix := baseURL + "/gdcs-" + e.Version
	var files []string
	if e.Version != "2.0.0" {
		files = append(files, "- [GigaGopher · SVG, PNG, WebP and JPEG XL]("+prefix+"-gigagopher.tar.gz)")
	}
	for _, file := range [][2]string{
		{".pdf", "Standard · PDF"}, {"-validation.pdf", "Validation report · PDF"},
		{"-config.tar.gz", "Configurations"}, {"-directives.tar.gz", "JSON, schema and CSV"},
		{"-conformity.tar.gz", "Docker conformity kit"}, {"-ci.tar.gz", "CI templates"},
		{"-experiments.tar.gz", "Experimental evidence"}, {"-source.tar.gz", "Source"},
		{".spdx.jsonld", "SPDX 3.0.1 inventory"},
	} {
		files = append(files, "- ["+file[1]+"]("+prefix+file[0]+")")
	}
	var note string
	if strings.HasPrefix(e.Version, "5.") {
		files = append(files, "- [Common Go mistakes · PDF]("+prefix+"-mistakes.pdf)", "- [Classroom projects]("+prefix+"-classroom.tar.gz)", "- [Mistake catalogue](../assets/mistakes.json)")
		files = append(files, "\n## Review inputs\n", "- [Directive changes from GDCS 4](../assets/changes-v5.json)",
			"- [Worked example checks](../assets/example-checks.json)", "- [Release plan example](../assets/plan.example.json)",
			"- [Project manifest example](../assets/project.example.json)", "- [Project schema](../assets/project.schema.json)",
			"- [Evidence schema](../assets/evidence.schema.json)")
	}
	if !e.oldLayout && tag != "v3.1.0" {
		files = append(files, "- [gdcs for Linux amd64]("+prefix+"-linux-amd64)",
			"- [gdcscheck for Linux amd64]("+baseURL+"/gdcscheck-"+e.Version+"-linux-amd64)")
		if e.Preview {
			note = "During review, use the pull request artifacts. These links become available when the candidate is published.\n\n"
		}
	}
	return note + "[GitHub release](" + repo + "/releases/tag/" + tag + ") · [Checksums](" + baseURL + "/SHA256SUMS)\n\n" +
		strings.Join(files, "\n") + "\n\n## Verify the release\n\nFrom a clone, run `gh release verify " + tag + "` and `gh release verify-asset " + tag + " FILE` for each downloaded file. Compare the SHA-256 digest before extracting."
}

func (e *edition) pages() error {
	if strings.HasPrefix(e.Version, "5.") {
		if err := e.practice(); err != nil {
			return err
		}
	}
	intro, err := e.intro()
	if err != nil {
		return err
	}
	if err = e.page("standard", "Go Defensive Coding Standard", "Reference", intro, nil); err != nil {
		return err
	}
	if err = e.page("directives", "Directive catalogue", "Reference", "", map[string]any{"catalogue": true}); err != nil {
		return err
	}
	for _, p := range []struct{ name, title, group, file string }{
		{"adoption", "Adoption guide", "Practice", "README.md"},
		{"migration", "Migrating from GDCS 3", "Practice", "docs/migration.md"},
		{"assurance", "Release assessments and assurance claims", "Practice", "docs/assurance.md"},
		{"aggregation", "Verify a release matrix", "Practice", "docs/aggregation.md"},
		{"resilience", "Integrity and continuity", "Practice", "docs/resilience.md"},
		{"operations", "Business obligations", "Practice", "docs/operations.md"},
		{"resilience-study", "Failure and recovery experiments", "Evidence", "docs/resilience-study.md"},
		{"migration-study", "Checker comparison", "Evidence", "docs/migration-study.md"},
		{"fixtures", "Fixture review", "Evidence", "docs/fixture-review.md"},
		{"self-assessment", "Applying GDCS to its implementation", "Evidence", "docs/self-assessment.md"},
		{"experiments", "Validation and experiment notes", "Evidence", "docs/validation.md"},
		{"mutation-study", "Mutants and fuzzing", "Evidence", "docs/mutation-study.md"},
		{"memory", "Memory measurements", "Evidence", "docs/memory.md"},
		{"continuous", "Uninterrupted workload", "Evidence", "docs/continuous.md"},
		{"lineage", "C standards crosswalk", "Evidence", "docs/lineage.md"},
		{"security", "Security controls", "Evidence", "docs/security.md"},
		{"conformity", "Conformity and evidence", "Practice", "docs/conformity.md"},
		{"changes", "Changelog", "Reference", "CHANGELOG.md"},
	} {
		if (p.name == "resilience" || p.name == "resilience-study") && !e.hasResilience() {
			continue
		}
		if p.name == "operations" && !e.hasOperations() {
			continue
		}
		if strings.HasPrefix(e.Version, "5.") {
			if p.name == "migration" {
				p.title = "Migrating from GDCS 4"
			}
		} else if p.name == "mutation-study" || p.name == "assurance" || p.name == "aggregation" {
			continue
		}
		if (p.name == "migration" || p.name == "self-assessment" || p.name == "migration-study" || p.name == "fixtures") && !(strings.HasPrefix(e.Version, "4.") || strings.HasPrefix(e.Version, "5.")) {
			continue
		}
		if strings.HasPrefix(e.Version, "2.") && p.name != "adoption" && p.name != "experiments" && p.name != "changes" {
			continue
		}
		if e.Version == "3.0.0-rc.1" && p.name == "continuous" {
			continue
		}
		body, readErr := e.source(p.file)
		if readErr != nil {
			return readErr
		}
		if err = e.page(p.name, p.title, p.group, body, nil); err != nil {
			return err
		}
	}
	if err = e.page("downloads", "Downloads · "+e.Path, "Reference", e.downloads(), nil); err != nil {
		return err
	}
	for i, d := range e.Rules {
		meta := map[string]any{"rule": true, "position": i}
		body := ""
		if e.oldLayout {
			body = e.legacyRule(d)
			meta = nil
		}
		if err = e.page(strings.ToLower(d.ID), d.ID+" · "+d.Title, "Directive", body, meta); err != nil {
			return err
		}
	}
	return nil
}
