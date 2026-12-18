// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"golang.org/x/text/unicode/norm"
)

type pdfObject struct {
	Value  json.RawMessage
	Stream struct{ Data []byte }
}

type pdfPage struct {
	Object   string
	Contents []string
	Outlines []struct{ Title string }
	links    map[string]bool
}

type document struct {
	Pages    []pdfPage
	Outlines []json.RawMessage
	QPDF     []json.RawMessage
	objects  map[string]pdfObject
	targets  map[string]int
	text     []string
}

func (pdf *document) object(id string, dst any) error {
	obj, ok := pdf.objects["obj:"+id]
	if !ok {
		return fmt.Errorf("unknown PDF reference %s", id)
	}
	return json.Unmarshal(obj.Value, dst)
}

// Follow the PDF name tree and page references independently of the printed
// page numbers. Typst emits one name array and direct links to XYZ destinations.
func (pdf *document) index() error {
	if len(pdf.QPDF) != 2 || len(pdf.Pages) == 0 || len(pdf.Outlines) < 5 {
		return fmt.Errorf("missing pages, objects or outline")
	}
	if err := json.Unmarshal(pdf.QPDF[1], &pdf.objects); err != nil {
		return err
	}
	var trailer struct {
		Root string `json:"/Root"`
	}
	if err := json.Unmarshal(pdf.objects["trailer"].Value, &trailer); err != nil {
		return err
	}
	var catalogue struct {
		Names struct {
			Dests struct {
				Names []string `json:"/Names"`
			} `json:"/Dests"`
		} `json:"/Names"`
	}
	if err := pdf.object(trailer.Root, &catalogue); err != nil {
		return err
	}
	names := catalogue.Names.Dests.Names
	if len(names)%2 != 0 {
		return fmt.Errorf("unpaired PDF names")
	}
	pdf.targets = make(map[string]int)
	idPage := make(map[string]int)
	for i, p := range pdf.Pages {
		idPage[p.Object] = i
	}
	for i := 0; i < len(names); i += 2 {
		destination, err := pdf.destination(names[i+1], idPage)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(names[i], "u:")
		if _, duplicate := pdf.targets[name]; duplicate {
			return fmt.Errorf("duplicate PDF label %s", name)
		}
		pdf.targets[name] = destination
	}
	for i := range pdf.Pages {
		if err := pdf.links(i, idPage); err != nil {
			return fmt.Errorf("page %d: %w", i+1, err)
		}
	}
	return nil
}

func (pdf *document) destination(id string, idPage map[string]int) (int, error) {
	var dest []json.RawMessage
	if err := pdf.object(id, &dest); err != nil {
		return 0, err
	}
	var key string
	if len(dest) == 0 || json.Unmarshal(dest[0], &key) != nil {
		return 0, fmt.Errorf("invalid PDF destination %q", id)
	}
	i, ok := idPage[key]
	if !ok {
		return 0, fmt.Errorf("invalid destination page %q", key)
	}
	return i, nil
}

func (pdf *document) links(i int, idPage map[string]int) error {
	p := &pdf.Pages[i]
	p.links = make(map[string]bool)
	var obj struct {
		Annots []string `json:"/Annots"`
	}
	if err := pdf.object(p.Object, &obj); err != nil {
		return err
	}
	for _, id := range obj.Annots {
		var link struct {
			Action struct {
				URL string `json:"/URI"`
			} `json:"/A"`
			Dest string `json:"/Dest"`
		}
		if err := pdf.object(id, &link); err != nil {
			return err
		}
		if strings.HasPrefix(link.Action.URL, "u:https://") {
			continue
		}
		if key, ok := strings.CutPrefix(link.Dest, "u:"); ok {
			if _, found := pdf.targets[key]; !found {
				return fmt.Errorf("missing destination label %q", key)
			}
			p.links[key] = true
		} else if _, err := pdf.destination(link.Dest, idPage); err != nil {
			return err
		}
	}
	return nil
}

func readPDF(ctx context.Context, file string) (*document, error) {
	body, err := host.Capture(ctx, "qpdf", "--json", "--json-key=pages", "--json-key=outlines", "--json-key=qpdf", "--json-stream-data=inline", file)
	if err != nil {
		return nil, err
	}
	var pdf document
	if err = json.Unmarshal(body, &pdf); err != nil {
		return nil, err
	}
	if err = pdf.index(); err != nil {
		return nil, err
	}
	raw, err := host.Capture(ctx, "pdftotext", "-raw", file, "-")
	if err != nil {
		return nil, err
	}
	pdf.text = strings.Split(strings.TrimSuffix(string(raw), "\f"), "\f")
	if len(pdf.text) != len(pdf.Pages) || !strings.Contains(string(raw), "MPL-2.0") {
		return nil, fmt.Errorf("text extraction or license check failed")
	}
	if err = pdfGeometry(ctx, file); err != nil {
		return nil, err
	}
	return &pdf, nil
}

func pdfGeometry(ctx context.Context, file string) error {
	raw, err := host.Capture(ctx, "pdffonts", file)
	if err != nil {
		return err
	}
	fonts := make(map[string]bool)
	for i, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if i < 2 {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 || fields[len(fields)-5] != "yes" {
			return fmt.Errorf("missing embedded font %q", line)
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(fields[0][strings.IndexByte(fields[0], '+')+1:], "+"), "-")
		fonts[name] = true
	}
	if len(fonts) != 2 || !fonts["SourceCodePro"] || !fonts["SourceSans3"] {
		return fmt.Errorf("incorrect font set %v", fonts)
	}
	bounds, err := host.Capture(ctx, "pdftotext", "-bbox", file, "-")
	if err != nil {
		return err
	}
	words := regexp.MustCompile(`<word xMin="([0-9.-]+)" yMin="[0-9.-]+" xMax="([0-9.-]+)"`).FindAllSubmatch(bounds, -1)
	if len(words) == 0 || bytes.Count(bounds, []byte("<word ")) != len(words) {
		return fmt.Errorf("missing word bounds")
	}
	for _, word := range words {
		left, first := strconv.ParseFloat(string(word[1]), 64)
		right, last := strconv.ParseFloat(string(word[2]), 64)
		if first != nil || last != nil || left <= 49 || right >= 547 {
			return fmt.Errorf("word outside print margins: %s", word[0])
		}
	}
	return nil
}

func compact(s string) string { return strings.Join(strings.Fields(norm.NFKC.String(s)), "") }

func (pdf *document) paint(page int) []byte {
	var paint []byte
	for _, id := range pdf.Pages[page].Contents {
		paint = append(paint, pdf.objects["obj:"+id].Stream.Data...)
	}
	return paint
}

// The mascot is vector art. Check the alt text and drawing commands in
// the same marked content on page one, independently of the PDF metadata.
func (pdf *document) cover(title, version string) error {
	first := compact(pdf.text[0])
	for _, want := range []string{title, "Edition " + version, "MPL-2.0"} {
		if !strings.Contains(first, compact(want)) {
			return fmt.Errorf("cover missing %s", want)
		}
	}
	_, span, _ := bytes.Cut(pdf.paint(0), []byte("/Alt(GigaGopher "))
	figure, _, closed := bytes.Cut(span, []byte("EMC"))
	if !closed || !bytes.Contains(figure, []byte(" c ")) {
		return errors.New("missing GigaGopher cover illustration")
	}
	return nil
}

func (pdf *document) checkEntry(d *directive) error {
	n, ok := pdf.targets[d.ID]
	if !ok || n < 1 || len(d.Examples) != 2 {
		return fmt.Errorf("missing PDF entry or pair")
	}
	raw := pdf.text[n]
	head, _, _ := strings.Cut(raw, "\n")
	if !strings.Contains(head, d.ID) {
		return fmt.Errorf("incorrect running header on page %d", n+1)
	}
	text := compact(raw)
	for _, field := range []string{d.Requirement, d.Gloss, d.Evidence, d.Limitations} {
		if field == "" || !strings.Contains(text, compact(field)) {
			return fmt.Errorf("missing wording %q", field)
		}
	}
	paint := pdf.paint(n)
	for _, ex := range d.Examples {
		expected := compact(ex.Caption + ex.Language + ex.source(true))
		if !strings.Contains(text, expected) || !strings.Contains(text, compact(ex.Note)) {
			return fmt.Errorf("changed %s listing", ex.Caption)
		}
		if err := checkColors(ex, paint); err != nil {
			return err
		}
	}
	return nil
}

// Check the actual page stream. Typst paints the number gutter and code cell
// separately, using two fixed RGB triples and widths in points.
func checkColors(ex example, paint []byte) error {
	triple := "1 0.8901961 0.9019608"
	if ex.Tone == "good" {
		triple = "0.83137256 0.9529412 0.90588236"
	}
	expected := 0
	for _, line := range ex.Rows {
		if line.Marked {
			expected++
		}
	}
	for _, width := range []string{"27", "466.22833"} {
		command := []byte("cs " + triple + " scn 0 0 m " + width + " 0 l ")
		if got := bytes.Count(paint, command); expected == 0 || got != expected {
			return fmt.Errorf("%s highlights at %spt: got %d, expected %d", ex.Caption, width, got, expected)
		}
	}
	return nil
}

func (pdf *document) handbook(data *model) error {
	var bookmarks []string
	title := regexp.MustCompile(`^[A-Z]{3}-[0-9]{2} `)
	for i, p := range pdf.Pages {
		for _, o := range p.Outlines {
			if title.MatchString(o.Title) {
				id := o.Title[:6]
				if pdf.targets[id] != i {
					return fmt.Errorf("bookmark mismatch for %s", id)
				}
				bookmarks = append(bookmarks, id)
			}
		}
	}
	if len(bookmarks) != len(data.Directives) {
		return fmt.Errorf("incorrect bookmark count %d", len(bookmarks))
	}
	seen := make(map[int]bool)
	for i, d := range data.Directives {
		pageNumber := pdf.targets[d.ID]
		if bookmarks[i] != d.ID || seen[pageNumber] {
			return fmt.Errorf("missing or shared entry %s", d.ID)
		}
		seen[pageNumber] = true
		if err := pdf.checkEntry(&d); err != nil {
			return fmt.Errorf("%s: %w", d.ID, err)
		}
	}
	for name, ch := range data.Chapters {
		if len(ch.IDs) == 0 || pdf.targets[ch.IDs[0]] < 1 {
			return fmt.Errorf("invalid chapter %s", name)
		}
		summary := pdf.Pages[pdf.targets[ch.IDs[0]]-1]
		for _, id := range ch.IDs {
			if !summary.links[id] {
				return fmt.Errorf("no link to %s in chapter %s", id, name)
			}
		}
	}
	return nil
}

func (pdf *document) validation() error {
	if len(pdf.text) < 3 || !strings.Contains(strings.Join(pdf.text, "\n"), "Conclusions") {
		return fmt.Errorf("incomplete validation report")
	}
	var sequence []string
	for _, pair := range regexp.MustCompile(`(?m)^([0-9]+)\.`).FindAllStringSubmatch(strings.Join(pdf.text[2:], "\n"), 6) {
		sequence = append(sequence, pair[1])
	}
	if len(sequence) < 6 || !slices.Equal(sequence[:6], []string{"1", "2", "3", "4", "5", "6"}) {
		return fmt.Errorf("unexpected hypothesis numbering %v", sequence)
	}
	return nil
}

func capturePage(ctx context.Context, file, label string, number int, gray bool) error {
	args := []string{"-singlefile", "-r", "119", "-f", strconv.Itoa(number), "-l", strconv.Itoa(number)}
	if gray {
		args = append(args, "-gray")
	}
	args = append(args, "-png", file)
	raw, err := host.Capture(ctx, "pdftoppm", args...)
	if err != nil {
		return err
	}
	return host.Write(gallery+label+".png", raw)
}

func (data *model) documents(ctx context.Context) error {
	var counts []string
	for _, v := range []struct{ suffix, name, title string }{
		{"", "handbook", "Go Defensive Coding Standard"},
		{"-validation", "validation", "Validation and experiment notes"},
		{"-mistakes", "mistakes", "Common Go Mistakes"},
	} {
		file := "build/gdcs-" + data.Version + v.suffix + ".pdf"
		pdf, err := readPDF(ctx, file)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if err = pdf.cover(v.title, data.Version); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		switch v.suffix {
		case "":
			if err = pdf.handbook(data); err != nil {
				return err
			}
			for _, shot := range []struct {
				id, name string
				offset   int
				gray     bool
			}{
				{"ERR-06", "after-pdf-err-06", 1, false}, {"MEM-10", "after-pdf-mem-10-gray", 1, true}, {"SEC-01", "after-pdf-summary", 0, false},
			} {
				if err = capturePage(ctx, file, shot.name, pdf.targets[shot.id]+shot.offset, shot.gray); err != nil {
					return err
				}
			}
		case "-validation":
			if err = pdf.validation(); err != nil {
				return err
			}
		case "-mistakes":
			page, checkErr := pdf.mistakes(data)
			if checkErr != nil {
				return checkErr
			}
			if err = capturePage(ctx, file, "after-pdf-challenge", page, false); err != nil {
				return err
			}
			if err = capturePage(ctx, file, "after-pdf-mistakes-cover", 1, false); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unknown volume %s", v.suffix)
		}
		raw, err := host.Read(file)
		if err != nil {
			return err
		}
		if err = host.Write(review+"GDCS-"+v.name+"-preview.pdf", raw); err != nil {
			return err
		}
		counts = append(counts, fmt.Sprintf("- %s proof, %d pages", v.name, len(pdf.Pages)))
	}
	const before = "build/previous.pdf"
	prior, err := host.Read(before)
	if err == nil {
		if host.Sum(prior) != "3a5802dbab7806307c60f0a6f61b2dd0d2e3080f96f12dfc815b69f9e7da1e17" {
			return fmt.Errorf("incorrect prior edition PDF")
		}
		if err = capturePage(ctx, before, "before-pdf-err-06", 24, false); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	qpdf, err := host.Capture(ctx, "qpdf", "--version")
	if err != nil {
		return err
	}
	run, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	poppler, err := exec.CommandContext(run, "pdftotext", "-v").CombinedOutput()
	if err != nil {
		return err
	}
	tools := []string{data.chrome, strings.SplitN(string(qpdf), "\n", 2)[0], strings.SplitN(string(poppler), "\n", 2)[0]}
	readme := `<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# GDCS ` + data.Version + ` review

` + strings.Join(counts, "\n") + `

Open the PDFs directly and compare the images in screens. See coverage.md for
the example inventory. Verify the archive after extraction with ` + "`sha256sum -c SHA256SUMS`." + `

Serve the site directory on a local HTTP server. Open the path
/go-defensive-coding-standard/` + data.Path + `/standard/ to read the edition.
Download links target the corresponding GitHub release once published.

Proof tools were ` + strings.Join(tools, ", ") + `.
`
	return host.Write(review+"README.md", []byte(readme))
}
