// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (e *edition) standard() (string, error) {
	guide, err := e.guide()
	if err != nil {
		return "", err
	}
	guide, err = e.convert("docs/standard.md", guide, "Reference checks")
	if err != nil {
		return "", err
	}
	out := []string{`#chapter("Using the handbook")`,
		"The highlighted lines isolate the decision in each worked pair. Each example illustrates one property under the stated assumptions. Configuration and review records are illustrative. The validation report identifies the experiments that were actually run.", guide}
	if strings.HasPrefix(e.Version, "5.") {
		for _, part := range []struct{ title, file string }{
			{"Release assessments and assurance claims", "docs/assurance.md"},
			{"Verify a release matrix", "docs/aggregation.md"},
			{"Integrity and continuity", "docs/resilience.md"},
			{"Business obligations", "docs/operations.md"},
		} {
			if part.file == "docs/resilience.md" && !e.hasResilience() {
				continue
			}
			if part.file == "docs/operations.md" && !e.hasOperations() {
				continue
			}
			data, readErr := fs.ReadFile(e.src, part.file)
			if readErr != nil {
				return "", readErr
			}
			body, convertErr := e.convert(part.file, string(data), part.title)
			if convertErr != nil {
				return "", convertErr
			}
			out = append(out, "#chapter("+quote(part.title)+")", body)
		}
	}
	for _, name := range e.order {
		ch := e.Chapters[name]
		out = append(out, "#chapter("+quote(name+"  ·  "+ch.Title)+")", textArg(ch.Introduction))
		cells := []string{"#gridtable((57pt, 1fr, 70pt, 76pt, 34pt), [ID], [Directive], [Level], [Verification], [Page],"}
		for _, id := range ch.IDs {
			d := e.Rules[e.Position[id]]
			cells = append(cells, fmt.Sprintf("..lookup(%s, %s, (%s, %s)),", quote(id), quote(d.Title), quote(d.Level), quote(d.Verification)))
		}
		caption, code, ok := strings.Cut(ch.Example, "\n\n")
		if !ok {
			return "", fmt.Errorf("chapter example missing in %s", name)
		}
		converted, convertErr := e.convert("docs/standard.md", code, strings.Trim(caption, "*"))
		if convertErr != nil {
			return "", convertErr
		}
		out = append(out, strings.Join(cells, "\n")+")", converted)
		for _, id := range ch.IDs {
			out = append(out, fmt.Sprintf("#entry(rules.at(%d))", e.Position[id]))
		}
	}
	indexes, err := e.indexes()
	if err != nil {
		return "", err
	}
	out = append(out, indexes...)
	return strings.Join(out, "\n\n"), nil
}

func (e *edition) indexes() ([]string, error) {
	out := []string{`#chapter("Directive index")`, `#columns(2, gutter: 18pt)[`}
	ordered := slices.Clone(e.Rules)
	slices.SortStableFunc(ordered, func(a, b *rule) int { return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)) })
	for _, d := range ordered {
		out = append(out, fmt.Sprintf(`#block(breakable: false, spacing: 7pt)[#link(<%s>)[#text(size: 10pt, %s) #h(1fr) #text(size: 9pt, weight: 600, "%s") #box(width: 18pt, align(right, context text(size: 9pt, str(counter(page).at(<%s>).first()))))]]`, d.ID, quote(d.Title), d.ID, d.ID))
	}
	out = append(out, "]", `#chapter("Experiment index")`,
		"These identifiers link to the related study areas in the validation report. They indicate the scope of the evidence. A related experiment may cover only one clause.")
	batteryID := regexp.MustCompile(`^B[0-9]+$`)
	for _, key := range slices.Sorted(maps.Keys(e.Batteries)) {
		if !batteryID.MatchString(key) {
			return nil, fmt.Errorf("invalid battery %q", key)
		}
		out = append(out, fmt.Sprintf("#block(spacing: 7pt)[*%s* #h(5pt) %s] <%s>", key, textArg(e.Batteries[key]), key))
	}
	out = append(out, `#chapter("References")`)
	refID := regexp.MustCompile(`^[0-9]+$`)
	for _, key := range slices.Sorted(maps.Keys(e.References)) {
		ref := e.References[key]
		if !refID.MatchString(key) || !strings.HasPrefix(ref.URL, "https://") {
			return nil, fmt.Errorf("invalid reference %q", key)
		}
		out = append(out, fmt.Sprintf("#block(spacing: 7pt)[*%s* #h(5pt) #link(%s)[%s]] <ref%s>", key, quote(ref.URL), textArg(ref.Title), key))
	}
	return out, nil
}

func (e *edition) validation() (string, error) {
	data, err := fs.ReadFile(e.src, "docs/validation.md")
	if err != nil {
		return "", err
	}
	intro, remaining, first := strings.Cut(string(data), "## B01")
	results, conclusion, last := strings.Cut(remaining, "## Conclusions")
	if !first || !last {
		return "", fmt.Errorf("validation report requires B01 and Conclusions headings")
	}
	var out []string
	for _, chapter := range []struct{ name, body, file string }{
		{"Study design", intro, ""},
		{"Observations by battery", "## B01" + results, ""},
		{"Service and supply-chain experiments", "", "docs/security.md"},
		{"Allocation, retention and garbage collection", "", "docs/memory.md"},
		{"Uninterrupted workload measurements", "", "docs/continuous.md"},
		{"Mutants and fuzzing", "", "docs/mutation-study.md"},
		{"Failure and recovery experiments", "", "docs/resilience-study.md"},
		{"Conclusions", conclusion, ""},
	} {
		if chapter.file == "docs/resilience-study.md" && !e.hasResilience() {
			continue
		}
		body := chapter.body
		if chapter.file == "" {
			chapter.file = "docs/validation.md"
		} else {
			raw, readErr := fs.ReadFile(e.src, chapter.file)
			if readErr != nil {
				return "", readErr
			}
			body = string(raw)
		}
		converted, convertErr := e.convert(chapter.file, body, chapter.name)
		if convertErr != nil {
			return "", convertErr
		}
		out = append(out, "#chapter("+quote(chapter.name)+")", converted)
	}
	return strings.Join(out, "\n\n"), nil
}

// Keep the calendar day recorded by the committer on all covers. Typst
// needs the corresponding Unix timestamp regardless of the builder's zone.
func bookDate(raw string) (string, string, error) {
	stamp, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
	if err != nil {
		return "", "", err
	}
	return stamp.Format("02 January 2006"), strconv.FormatInt(stamp.Unix(), 10), nil
}

func (e *edition) books(ctx context.Context) error {
	raw, err := exec.CommandContext(ctx, "git", "log", "-1", "--format=%cI").Output()
	if err != nil {
		return err
	}
	date, epoch, err := bookDate(string(raw))
	if err != nil {
		return err
	}
	for _, d := range e.Rules {
		for i := range d.Examples {
			d.Examples[i].expandTabs()
		}
	}
	entries, err := json.Marshal(e.Rules)
	if err != nil {
		return err
	}
	if err = write(e.root, "build/entries.json", entries); err != nil {
		return err
	}
	template, err := fs.ReadFile(e.src, "publishing/book.typ")
	if err != nil {
		return err
	}
	editionmark := "Edition " + e.Version
	for _, volume := range []struct {
		suffix, title, subtitle string
		body                    func() (string, error)
	}{
		{"", "Go Defensive\nCoding Standard", "Requirements and practice", e.standard},
		{"-validation", "Validation and\nexperiment notes", "Go 1.26.12 and Go 1.27.5", e.validation},
		{"-mistakes", "Common Go\nMistakes", "165 exercises and 33 challenges", e.mistakesBook},
	} {
		content, buildErr := volume.body()
		if buildErr != nil {
			return buildErr
		}
		code := fmt.Sprintf(`#let editionmark = %s
#let rules = json("entries.json")
#set document(title: %s, author: "FredericCJ")
%s
#cover(%s, %s, editionmark, %s)

%s`, quote(editionmark), quote("GDCS · "+strings.ReplaceAll(volume.title, "\n", " ")), template, quote(volume.title), quote(volume.subtitle), quote(date), content)
		prefix := "build/gdcs-" + e.Version + volume.suffix
		if err = write(e.root, prefix+".typ", []byte(code)); err != nil {
			return err
		}
		if err = compile(ctx, prefix, epoch); err != nil {
			return fmt.Errorf("%s: %w", volume.title, err)
		}
	}
	return nil
}

func compile(ctx context.Context, prefix, epoch string) error {
	run, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(run, "typst", "compile", "--root", ".", "--ignore-system-fonts", "--font-path", fontDir)
	command.Args = append(command.Args, prefix+".typ", prefix+".pdf")
	command.Env = append(os.Environ(), "SOURCE_DATE_EPOCH="+epoch)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}
