// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

type token [2]string

type line struct {
	Number int     `json:"n"`
	Marked bool    `json:"marked"`
	Tokens []token `json:"tokens"`
}

type listing struct {
	Language string `json:"language"`
	Caption  string `json:"caption"`
	Tone     string `json:"tone"`
	Note     string `json:"note"`
	Rows     []line `json:"rows"`
	syntax   string
	source   string
}

// A nil syntax map uses the current lexer. Historical spans preserve the exact
// v3.1.0 markup while leaving its source exclusively in the original Git tree.
type syntax map[string][]string

func highlights(spec string, size int) (map[int]bool, error) {
	marked := make(map[int]bool)
	if spec == "" {
		return marked, nil
	}
	valid := regexp.MustCompile(`^[1-9][0-9]*(?:-[1-9][0-9]*)?$`)
	for _, item := range strings.Split(spec, ",") {
		if !valid.MatchString(item) {
			return nil, fmt.Errorf("invalid focus %q", item)
		}
		a, b, ok := strings.Cut(item, "-")
		if !ok {
			b = a
		}
		first, err := strconv.Atoi(a)
		if err != nil {
			return nil, err
		}
		last, err := strconv.Atoi(b)
		if err != nil {
			return nil, err
		}
		if first > last || last > size {
			return nil, fmt.Errorf("focus outside listing %q", item)
		}
		for n := first; n <= last; n++ {
			if marked[n] {
				return nil, fmt.Errorf("overlapping focus %q", item)
			}
			marked[n] = true
		}
	}
	return marked, nil
}

func category(k chroma.TokenType) string {
	switch {
	case k.InCategory(chroma.Comment):
		return "comment"
	case k.InSubCategory(chroma.String) || k == chroma.GenericInserted:
		return "string"
	case k.InSubCategory(chroma.Number) || k == chroma.GenericDeleted:
		return "numeric"
	case k.InCategory(chroma.Keyword):
		return "keyword"
	case k.InSubCategory(chroma.NameBuiltin) || k == chroma.NameClass:
		return "builtin"
	case k.InSubCategory(chroma.NameFunction) || k == chroma.NameTag || k == chroma.NameAttribute:
		return "function"
	case k.InCategory(chroma.Operator):
		return "operator"
	default:
		return "plain"
	}
}

func lexer(name string) (chroma.Lexer, error) {
	if name != "text" && name != "gomod" {
		l := lexers.Get(name)
		if l == nil {
			return nil, fmt.Errorf("no lexer for %q", name)
		}
		return l, nil
	}
	return chroma.NewLexer(&chroma.Config{Name: name}, func() chroma.Rules {
		patterns := []chroma.Rule{
			{Pattern: `^[^\n]+?(?=  +|: )`, Type: chroma.NameAttribute},
			{Pattern: `\b[0-9a-f]{2}\b`, Type: chroma.Number},
			{Pattern: "->", Type: chroma.Operator},
		}
		if name == "gomod" {
			patterns = []chroma.Rule{
				{Pattern: "//.*", Type: chroma.Comment},
				{Pattern: `\b(module|go|toolchain|require|replace|exclude|retract|tool|godebug)\b`, Type: chroma.Keyword},
				{Pattern: `v?[0-9]+\.[0-9]+(?:\.[0-9]+)?`, Type: chroma.Number},
				{Pattern: "=>", Type: chroma.Operator},
			}
		}
		return chroma.Rules{"root": append(patterns, chroma.Rule{Pattern: `\s|.`, Type: chroma.Text})}
	})
}

// Tokenize the complete fragment first so multiline comments and literals keep
// their classification. Recheck the round trip before either publication uses it.
func tokenize(code, name string) ([][]token, error) {
	l, err := lexer(name)
	if err != nil {
		return nil, err
	}
	it, err := l.Tokenise(nil, code)
	if err != nil {
		return nil, err
	}
	lines := [][]token{{}}
	var roundtrip fragments
	for t := it(); t != chroma.EOF; t = it() {
		roundtrip.add(t.Value)
		for i, s := range strings.Split(t.Value, "\n") {
			if i > 0 {
				lines = append(lines, []token{})
			}
			if s != "" {
				n := len(lines) - 1
				lines[n] = append(lines[n], token{category(t.Type), s})
			}
		}
	}
	if code != roundtrip.String() {
		return nil, fmt.Errorf("%s lexer changed source", name)
	}
	return lines, nil
}

// Each archived line is a run list of style initials and UTF-8 byte lengths.
// For example k4p1 is four keyword bytes followed by a plain byte.
func (styles syntax) replay(language, code string) ([][]token, error) {
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(language+"\x00"+code)))
	runs := styles[key]
	lines := strings.Split(code, "\n")
	if len(runs) != len(lines) {
		return nil, fmt.Errorf("missing archived tokens %s", key)
	}
	classes := map[byte]string{'p': "plain", 's': "string", 'c': "comment", 'k': "keyword", 'n': "numeric", 'o': "operator", 'b': "builtin", 'f': "function"}
	result := make([][]token, len(lines))
	for i, s := range lines {
		result[i] = []token{}
		for run := runs[i]; len(run) > 0; {
			class := classes[run[0]]
			end := 1
			for end < len(run) && run[end] >= '0' && run[end] <= '9' {
				end++
			}
			width, err := strconv.Atoi(run[1:end])
			if err != nil || class == "" || width <= 0 || width > len(s) || !utf8.ValidString(s[:width]) {
				return nil, fmt.Errorf("archive token at line %d in %s", i+1, key)
			}
			result[i] = append(result[i], token{class, s[:width]})
			run, s = run[end:], s[width:]
		}
		if s != "" {
			return nil, fmt.Errorf("short archived line %d in %s", i+1, key)
		}
	}
	return result, nil
}

func (styles syntax) listing(ex example, language, caption, tone string) (listing, error) {
	names := map[string]string{"go": "Go", "sh": "Shell", "ini": "INI", "text": "Record", "diff": "Diff", "json": "JSON", "yaml": "YAML", "toml": "TOML", "gomod": "go.mod"}
	display := names[language]
	if display == "" || len(ex.Code) > 1<<20 || strings.ContainsAny(ex.Code, "\r\x00") || strings.TrimSpace(ex.Code) == "" || !utf8.ValidString(ex.Code) {
		return listing{}, fmt.Errorf("invalid %s listing for %s", language, caption)
	}
	marked, err := highlights(ex.Focus, strings.Count(ex.Code, "\n")+1)
	if err != nil {
		return listing{}, err
	}
	var lines [][]token
	if styles != nil {
		lines, err = styles.replay(display, ex.Code)
	} else {
		lines, err = tokenize(ex.Code, language)
	}
	if err != nil {
		return listing{}, fmt.Errorf("%s: %w", caption, err)
	}
	l := listing{Language: display, Caption: caption, Tone: tone, Note: ex.Note, syntax: language, source: ex.Code}
	for i, tokens := range lines {
		l.Rows = append(l.Rows, line{Number: i + 1, Marked: marked[i+1], Tokens: tokens})
	}
	return l, nil
}

func (styles syntax) fence(spec, code, caption string) (listing, error) {
	fields := strings.Fields(spec)
	ex := example{Code: strings.TrimSuffix(code, "\n")}
	if len(fields) == 2 && strings.HasPrefix(fields[1], "focus=") {
		ex.Focus = strings.TrimPrefix(fields[1], "focus=")
	} else if len(fields) != 1 {
		return listing{}, fmt.Errorf("invalid fence %q", spec)
	}
	return styles.listing(ex, fields[0], caption, "neutral")
}

func (l *listing) expandTabs() {
	for _, r := range l.Rows {
		col := 0
		for i, t := range r.Tokens {
			var value fragments
			for _, c := range t[1] {
				if c == '\t' {
					count := 8 - col%8
					value.add(strings.Repeat(" ", count))
					col += count
				} else {
					value.add(string(c))
					col++
				}
			}
			r.Tokens[i][1] = value.String()
		}
	}
}
