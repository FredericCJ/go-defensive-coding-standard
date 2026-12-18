// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package rc3study

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"html"
	"html/template"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// The catalogue accepts a single opaque item key. Percent and plus signs
// in the decoded name are literal characters. This helper observes the
// names presented to authorization and lookup, without doing either.
func itemNames(t *testing.T, wire string, singleParse bool) (checked, used string) {
	t.Helper()
	params, err := url.ParseQuery(wire)
	if err != nil {
		t.Fatal(err)
	}
	values := params["item"]
	if len(values) == 0 || len(params) != 1 {
		return "", ""
	}
	checked = params.Get("item")
	if singleParse {
		if len(values) != 1 || checked == "" {
			return "", ""
		}
		return checked, checked
	}
	// The adapter takes the last occurrence and treats it as wire text.
	used, err = url.QueryUnescape(values[len(values)-1])
	if err != nil {
		t.Fatal(err)
	}
	return checked, used
}

func TestCanonicalQuery(t *testing.T) {
	for _, tc := range []struct{ wire, checked, used, safe string }{
		{"item=east&item=west", "east", "west", ""},
		{"item=east&%69tem=west", "east", "west", ""},
		{"item=blue%252D7", "blue%2D7", "blue-7", "blue%2D7"},
		{"item=A%2BB", "A+B", "A B", "A+B"},
		{"item=blue%2D7", "blue-7", "blue-7", "blue-7"},
	} {
		if checked, used := itemNames(t, tc.wire, false); checked != tc.checked || used != tc.used {
			t.Fatalf("unexpected adapter trace for %q: %q then %q", tc.wire, checked, used)
		}
		if checked, used := itemNames(t, tc.wire, true); checked != tc.safe || used != tc.safe {
			t.Fatalf("identity lost for %q: %q then %q", tc.wire, checked, used)
		}
	}
}

func renderField(t *testing.T, layout, value string) string {
	t.Helper()
	page, err := template.New("receipt").Parse(layout)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err = page.Execute(&out, value); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestStoredRendering(t *testing.T) {
	// The same stored annotation is a text node and a quoted attribute.
	// Literal entity spellings must survive a single rendering pass.
	for _, note := range []string{"<mark>paid</mark>", `R&D "west" &lt;`, "paid"} {
		flat := `<p title="` + note + `">` + note + "</p>"
		safe := renderField(t, `<p title="{{.}}">{{.}}</p>`, note)
		if (flat == safe) != (note == "paid") {
			t.Fatalf("unexpected raw interpolation for %q", note)
		}
		if strings.Contains(note, "<mark>") && strings.Count(flat, "<mark>") != 2 {
			t.Fatal("missing stored markup witness")
		}
		attribute, body, found := strings.Cut(strings.TrimPrefix(safe, `<p title="`), `">`)
		text := strings.TrimSuffix(body, "</p>")
		if !found || strings.ContainsAny(attribute, `"<>`) || strings.ContainsAny(text, "<>") ||
			html.UnescapeString(attribute) != note || html.UnescapeString(text) != note {
			t.Fatalf("lost text or markup boundary in %q", safe)
		}
	}
}

func TestDestinationPolicy(t *testing.T) {
	// The template can render valid links outside this export's contract.
	// No request is sent. The route and host are fixed by the report.
	for _, tc := range []struct {
		address string
		allowed bool
	}{
		{"http://reports.invalid/receipt", false},
		{"https://archive.invalid/receipt", false},
		{"https://reports.invalid/receipt?memo=R%26D&tax=0", true},
	} {
		const link = `<a href="{{.}}">receipt</a>`
		loose := renderField(t, link, tc.address)
		if html.UnescapeString(loose) != `<a href="`+tc.address+`">receipt</a>` {
			t.Fatalf("unexpected template-only decision for %q", tc.address)
		}
		dst, err := url.Parse(tc.address)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		if dst.Scheme == "https" && dst.Host == "reports.invalid" && dst.User == nil &&
			dst.EscapedPath() == "/receipt" && dst.Fragment == "" {
			out = renderField(t, link, dst.String())
		}
		if tc.allowed && out != loose || !tc.allowed && out != "" {
			t.Fatalf("unexpected destination decision for %q", tc.address)
		}
	}
}

func TestLogBoundaries(t *testing.T) {
	type event struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	for _, note := range []string{"review\r\naction=archived", `review\naction=archived`, "review"} {
		row := event{Action: "pending", Note: note}
		flat := "action=" + row.Action + " note=" + row.Note + "\n"
		if strings.Contains(flat, "\naction=archived\n") != strings.ContainsRune(note, '\n') {
			t.Fatalf("unexpected flat log boundary for %q", note)
		}
		var out bytes.Buffer
		if err := json.NewEncoder(&out).Encode(row); err != nil {
			t.Fatal(err)
		}
		if bytes.Count(out.Bytes(), []byte{'\n'}) != 1 || bytes.ContainsRune(out.Bytes(), '\r') {
			t.Fatal("expected one complete JSON line")
		}
		var got event
		if err := json.Unmarshal(out.Bytes(), &got); err != nil || got != row {
			t.Fatalf("changed event after export: %+v, %v", got, err)
		}
	}
}

// The modeled importer ignores leading ASCII whitespace and recognizes
// these four formula prefixes. Reject ambiguous text before writing any row.
// The test examines decoded fields and never runs a spreadsheet engine.
func exportNote(t *testing.T, note string, spreadsheet bool) string {
	t.Helper()
	if spreadsheet {
		first := strings.TrimLeft(note, " \t\r\n")
		if first != "" && strings.ContainsAny(first[:1], "=+-@") {
			return ""
		}
	}
	var out strings.Builder
	w := csv.NewWriter(&out)
	if err := w.Write([]string{"review", note}); err != nil {
		t.Fatal(err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSpreadsheetExport(t *testing.T) {
	for _, tc := range []struct {
		note    string
		allowed bool
	}{
		{"=1+1", false}, {" \t=1+1", false}, {"+2", false}, {"-2", false}, {"@memo", false},
		{"price=2", true}, {"1+1", true}, {`R&D, "west"`, true}, {"", true},
	} {
		plain := exportNote(t, tc.note, false)
		rows, err := csv.NewReader(strings.NewReader(plain)).ReadAll()
		if err != nil || len(rows) != 1 || !slices.Equal(rows[0], []string{"review", tc.note}) {
			t.Fatalf("CSV round trip for %q: %v, %v", tc.note, rows, err)
		}
		checked := exportNote(t, tc.note, true)
		if tc.allowed && checked != plain || !tc.allowed && checked != "" {
			t.Fatalf("unexpected spreadsheet export for %q", tc.note)
		}
	}
}
