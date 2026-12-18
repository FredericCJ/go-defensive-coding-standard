// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	tables "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/util"
)

// Keep source text in quoted Typst string arguments. Never splice Markdown,
// example source, link labels or titles directly into executable markup.
func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`, "\r", `\r`).Replace(s) + `"`
}

func textArg(s string) string { return "#text(" + quote(s) + ")" }

type typesetter struct {
	src     []byte
	edition *edition
	origin  string
	caption string
}

func (p *typesetter) inline(node ast.Node) (string, error) {
	var out fragments
	err := ast.Walk(node, func(n ast.Node, open bool) (ast.WalkStatus, error) {
		if n == node {
			return ast.WalkContinue, nil
		}
		if !open {
			switch n.(type) {
			case *ast.Link, *ast.Emphasis:
				out.add("]")
			}
			return ast.WalkContinue, nil
		}
		switch part := n.(type) {
		case *ast.Text:
			raw := util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(part.Value(p.src))))
			if len(raw) > 0 {
				out.add(textArg(string(raw)))
			}
			if part.SoftLineBreak() || part.HardLineBreak() {
				out.add(" ")
			}
		case *ast.String:
			out.add(textArg(string(part.Value)))
		case *ast.CodeSpan:
			var literal fragments
			for child := part.FirstChild(); child != nil; child = child.NextSibling() {
				item, ok := child.(*ast.Text)
				if !ok {
					return ast.WalkStop, fmt.Errorf("unexpected code span node %T", child)
				}
				literal.add(strings.ReplaceAll(string(item.Value(p.src)), "\n", " "))
			}
			out.add("#raw(" + quote(literal.String()) + ")")
			return ast.WalkSkipChildren, nil
		case *ast.Link:
			prefix := "https://fredericcj.github.io" + base + p.edition.Path + "/"
			url := p.edition.destination(p.origin, string(part.Destination), prefix)
			if !strings.HasPrefix(url, "https://") {
				return ast.WalkStop, fmt.Errorf("unsupported print link %q in %s", url, p.origin)
			}
			out.add("#link(" + quote(url) + ")[")
		case *ast.Emphasis:
			out.add("#strong[")
		case *ast.AutoLink:
			if !strings.HasPrefix(string(part.URL(p.src)), "https://") {
				return ast.WalkStop, fmt.Errorf("unsupported automatic link")
			}
			out.add("#link(" + quote(string(part.URL(p.src))) + ")[" + textArg(string(part.Label(p.src))) + "]")
		default:
			return ast.WalkStop, fmt.Errorf("unsupported inline element %T", n)
		}
		return ast.WalkContinue, nil
	})
	return out.String(), err
}

func (p *typesetter) grid(table *tables.Table) (string, error) {
	var cells []string
	for row := table.FirstChild(); row != nil; row = row.NextSibling() {
		if row.ChildCount() != len(table.Alignments) {
			return "", fmt.Errorf("inconsistent table row")
		}
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			body, err := p.inline(cell)
			if err != nil {
				return "", err
			}
			cells = append(cells, "["+body+"]")
		}
	}
	return fmt.Sprintf("#gridtable(%d, %s)", len(table.Alignments), strings.Join(cells, ",")), nil
}

func (p *typesetter) sample(fence *ast.FencedCodeBlock) (string, error) {
	spec, code, err := fragment(fence, p.src)
	if err != nil {
		return "", err
	}
	ex, err := syntax(nil).fence(spec, code, p.caption)
	if err != nil {
		return "", err
	}
	ex.expandTabs()
	var pieces []string
	const maxLines = 28
	for start := 0; start < len(ex.Rows); start += maxLines {
		piece := ex
		piece.Rows = ex.Rows[start:min(start+maxLines, len(ex.Rows))]
		if start > 0 {
			piece.Caption += " (continued)"
		}
		raw, encodeErr := json.Marshal(piece)
		if encodeErr != nil {
			return "", encodeErr
		}
		pieces = append(pieces, "#sample(json(bytes("+quote(string(raw))+")))")
	}
	return strings.Join(pieces, "\n\n"), nil
}

func (p *typesetter) block(n ast.Node) (string, error) {
	switch node := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		return p.inline(node)
	case *ast.Heading:
		if node.Level == 1 {
			return "", nil
		}
		p.caption = strings.TrimSpace(string(node.Lines().Value(p.src)))
		body, err := p.inline(node)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("#heading(level: %d)[%s]", min(node.Level, 3), body), nil
	case *ast.FencedCodeBlock:
		return p.sample(node)
	case *tables.Table:
		return p.grid(node)
	case *ast.List:
		number := node.Start
		var out []string
		for item := node.FirstChild(); item != nil; item = item.NextSibling() {
			marker := "•"
			if node.IsOrdered() {
				marker = fmt.Sprintf("%d.", number)
				number++
			}
			var parts []string
			for content := item.FirstChild(); content != nil; content = content.NextSibling() {
				body, err := p.block(content)
				if err != nil {
					return "", err
				}
				parts = append(parts, body)
			}
			out = append(out, "#item("+quote(marker)+")["+strings.Join(parts, "\n\n")+"]")
		}
		return strings.Join(out, "\n\n"), nil
	case *ast.HTMLBlock:
		if strings.HasPrefix(strings.TrimSpace(string(node.Lines().Value(p.src))), "<!--") {
			return "", nil
		}
	}
	return "", fmt.Errorf("unsupported print element %T in %s", n, p.caption)
}

func (e *edition) convert(origin, source, caption string) (string, error) {
	p := typesetter{src: []byte(source), edition: e, origin: origin, caption: caption}
	document := markdown(p.src)
	var out []string
	for node := document.FirstChild(); node != nil; node = node.NextSibling() {
		body, err := p.block(node)
		if err != nil {
			return "", err
		}
		if body != "" {
			out = append(out, body)
		}
	}
	return strings.Join(out, "\n\n"), nil
}
