// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Historical editions are data. Never execute a script from a Git archive.
type historical struct{ tag, commit, digest string }

const historyOutput = "build/legacy-public"

// history lists immutable inputs in publication order. The latest candidate
// uses the Go renderer and its own templates directly from its signed tag.
func history() []historical {
	return []historical{
		{"v2.0.0", "bbd7b4fabfa78f3fe0d59f43c8bb72b6f7fdd696", "550b724a0d56f9bd4f18de9314c574a979a4334aba77dd8b6f29be6e613f4685"},
		{"v2.0.1", "4535f14280b89af3c272a1473650e8db96c55969", "50aa1587b00dc8fcbb9e85540ac9847a523dadaeb70a88a5c374c2f1bc782d76"},
		{"v3.0.0-rc.1", "8a828221a2e1dccc95f78215ecbb5a1059abe04a", "bfcd05ac2fbf6cc7be6f0c52457239c688c9089ef29546ae0f075e3e929c7bb1"},
		{"v3.0.0-rc.2", "f54e7a2554e4e676cd719f7e549dd5c655aa105b", "751d984b97c2ca173536ae3a932517f0de6bdc334f3295e87f2e54fe5ae7356d"},
		{"v3.0.0", "1b72ddc134a4473c9e329e0001225c0935083520", "31d1d6f5a250a318025504810000ed7e15e81db0f391822337436715910e26e6"},
		{"v3.1.0", "e976edd729abaa088a172b03f0416862f48e0f6e", "2bf68e486affa506f496e7029b476f887f6b0a8660124fc805704d2f65d2e74b"},
		{"v4.0.0-rc.1", "d83b9fdf43433daa7bfa6f654a8eda9c64631604", "92916294d645ac42aafe446673fde0324a88fcd10dae0117a20d1e180e04caec"},
		{"v4.0.0", "862287f98c3e403f47cef44fc95e79ae8799c2ff", "bad955a2735dd632e9fe8b776b24c9b0242f3035653bfddd5f06a54644982c98"},
		{"v5.0.0-rc.2", "6e9bc6a4b2163719407daca8ab3175c4e81d334a", "33547a11467d19131d87f56ea10b4f2f40ae25ab4158bfd3933b56712257193d"},
		{"v5.0.0-rc.3", "3086758128c078f0630db785eff21740a182b64a", "74a319b482982f0017d2510389bcc8b82cb11a2d163ef88681080a7714fa55a6"},
	}
}

func priorEditions(current string) []string {
	var tags []string
	for _, entry := range history() {
		if entry.tag != current {
			tags = append(tags, entry.tag)
		}
	}
	slices.Reverse(tags)
	return tags
}

func previousStable() string {
	var latest string
	for _, entry := range history() {
		if !strings.Contains(entry.tag, "-rc.") {
			latest = entry.tag
		}
	}
	return latest
}

func illustrated(tag string) bool {
	return tag == "v3.1.0" || strings.HasPrefix(tag, "v4.") || strings.HasPrefix(tag, "v5.")
}

func (e *edition) archives(ctx context.Context) error {
	for _, entry := range history() {
		if entry.tag == e.Path {
			continue
		}
		if err := e.archive(ctx, entry); err != nil {
			return fmt.Errorf("%s archive: %w", entry.tag, err)
		}
	}
	return nil
}

func (h historical) source(ctx context.Context) (fs.FS, error) {
	run, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$`).MatchString(h.tag) || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(h.commit) {
		return nil, fmt.Errorf("invalid tag or commit")
	}
	revision := exec.CommandContext(run, "git", "rev-parse", "--verify", "--end-of-options")
	revision.Args = append(revision.Args, h.tag+"^{commit}")
	actual, err := revision.Output()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(actual)) != h.commit {
		return nil, fmt.Errorf("unexpected commit for %s", h.tag)
	}
	args := []string{"archive", "--format=zip", h.commit, "--", "site", "docs", "README.md", "CHANGELOG.md"}
	if h.tag != "v2.0.0" {
		args = append(args, "assets/gigagopher")
	}
	if !strings.HasPrefix(h.tag, "v2.") {
		args = append(args, "standard/controls.json", "evidence/lineage/audit.json")
	}
	if illustrated(h.tag) {
		args = append(args, "standard/illustrations", "publishing/illustration.yaml", "publishing/fonts.json")
	}
	archive := exec.CommandContext(run, "git")
	archive.Args = append(archive.Args, args...)
	data, err := archive.Output()
	if err != nil {
		return nil, err
	}
	return zip.NewReader(bytes.NewReader(data), int64(len(data)))
}

// Hash the sorted paths and individual content digests, including all assets.
// Pins come from the public deployment and the verified candidate artifact.
func checkArchive(root fs.FS, expected string) error {
	var index fragments
	err := fs.WalkDir(root, ".", func(name string, info fs.DirEntry, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		index.add(fmt.Sprintf("%x  %s\n", sha256.Sum256(raw), name))
		return nil
	})
	if err != nil {
		return err
	}
	if digest := fmt.Sprintf("%x", sha256.Sum256([]byte(index.String()))); digest != expected {
		return fmt.Errorf("changed archived edition (%s)", digest)
	}
	return nil
}

func (e *edition) archive(ctx context.Context, h historical) error {
	src, err := h.source(ctx)
	if err != nil {
		return err
	}
	past, err := prepare(e.root, src, true)
	if err != nil {
		return err
	}
	if past.Path != h.tag {
		return fmt.Errorf("unexpected edition %s", past.Path)
	}
	if err = past.render(ctx, historyOutput); err != nil {
		return err
	}
	src, err = fs.Sub(e.root.FS(), historyOutput)
	if err != nil {
		return err
	}
	tree, err := fs.Sub(src, h.tag)
	if err != nil {
		return err
	}
	if err = checkArchive(tree, h.digest); err != nil {
		return err
	}
	if err = copyTree(e.root, src, h.tag, "public/"+h.tag); err != nil {
		return err
	}
	if h.tag == "v3.0.0" {
		// The first five editions referenced the same unversioned assets.
		for _, file := range []string{"filter.js", "book.css", "gigagopher.png", "gigagopher.webp"} {
			if err = copyFile(e.root, src, file, "public/"+file); err != nil {
				return err
			}
		}
		if err = copyFile(e.root, src, "index.html", "build/previous-home.html"); err != nil {
			return err
		}
	}
	if e.Preview && h.tag == previousStable() {
		home, readErr := fs.ReadFile(src, "index.html")
		if readErr != nil {
			return readErr
		}
		return e.landingPage(string(home))
	}
	return nil
}

func (e *edition) landingPage(home string) error {
	const marker = `<main id="main">`
	if strings.Count(home, marker) != 1 || !strings.Contains(home, base+previousStable()+"/standard/") {
		return fmt.Errorf("missing stable landing page")
	}
	banner := `<aside class="proof"><b>Release candidate</b> · <a href="` + base + e.Path + `/standard/">Explore GDCS ` + e.Path + `</a> · <a href="` + base + e.Path + `/experiments/">Read the evidence</a></aside>`
	home = strings.Replace(home, marker, marker+"\n"+banner, 1)
	return write(e.root, "public/index.html", []byte(home))
}

func (e *edition) legacyIntro() (string, error) {
	source, err := e.source("docs/standard.md")
	if err != nil {
		return "", err
	}
	source = regexp.MustCompile(`<a id="[^"]+"></a>`).ReplaceAllString(source, "")
	for _, name := range e.order {
		source = strings.ReplaceAll(source, "](#"+strings.ToLower(name)+")", "](../directives/?chapter="+name+")")
	}
	heads := regexp.MustCompile(`(?m)^### [A-Z]{3}-[0-9]+ `)
	return heads.ReplaceAllStringFunc(source, func(s string) string {
		key := strings.TrimSpace(s[4:])
		return "### [" + key + "](../" + strings.ToLower(key) + "/) "
	}), nil
}

func capitalize(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + value[1:]
}

func (e *edition) legacyRule(d *rule) string {
	var body fragments
	for _, line := range []string{
		"\n**" + d.Level + " · " + d.Verification + "** — " + d.Section, d.Requirement,
		"## Rationale", d.Rationale, "## Examples", "**Compliant** — " + d.Compliant,
		"**Noncompliant** — " + d.Noncompliant, "## Evidence", d.Evidence, d.Limits,
		"Related [experiment notes](../experiments/) · " + strings.Join(d.Tests, ", ") + ". A related battery may exercise only part of this rule.",
		"## Applicability", d.Applicability, "**Deviations** — " + capitalize(strings.ReplaceAll(d.Deviations, "-", " ")) + ".",
	} {
		body.add(line + "\n\n")
	}
	if !strings.HasPrefix(e.Version, "2.") {
		note := "Mappings document shared objectives and limits."
		if e.Version == "3.0.0-rc.1" {
			note = "MISRA mappings are provisional."
		}
		ancestry := strings.Join(d.Ancestry, ", ")
		if ancestry == "" {
			ancestry = "Go-specific or unmapped"
		}
		security := strings.Join(d.Controls, ", ")
		if security == "" {
			security = "No direct link"
		}
		body.add("## Assessment\n\n" + capitalize(d.Kind) + " · " + d.Scope + " · " + d.Analysis + " · " + strings.Join(d.Profiles, ", ") + "\n\n")
		body.add("Severity " + d.Risk.Severity + ", likelihood " + d.Risk.Likelihood + ", repair cost " + d.Risk.Remediation + ".\n\n")
		body.add("[C source comparison](../lineage/) · " + ancestry + ". " + note + "\n\n")
		body.add("[Security controls](../security/) · " + security + ".\n\n")
	}
	body.add("## References\n")
	for _, key := range d.References {
		ref := e.References[key]
		body.add("\n- [" + ref.Title + "](" + ref.URL + ")")
	}
	return body.String()
}
