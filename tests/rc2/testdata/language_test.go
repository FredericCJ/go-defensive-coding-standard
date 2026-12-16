// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestB25Evaluation(t *testing.T) {
	offset := 3
	next := func() [2]int {
		offset++
		return [2]int{offset}
	}
	// The old value must be captured explicitly. Observing a particular
	// result with a read and mutation in one expression proves no guarantee.
	start := offset
	field := next()
	if start != 3 || offset != 4 || field[0] != 4 {
		t.Fatal("CTL-07 snapshot")
	}

	_ = unsafe.Sizeof(next())
	_ = unsafe.Alignof(next())
	if offset != 4 {
		t.Fatal("CTL-08 size operand")
	}
	if len(next()) != 2 || cap(next()) != 2 || offset != 6 {
		t.Fatal("CTL-08 actual calls")
	}
	var p *[2]int
	count := 0
	for range *p {
		count++
	}
	if count != 2 {
		t.Fatal("CTL-08 constant range")
	}
	// Shadowing the builtin makes this an ordinary call.
	len := func([2]int) int { return 42 }
	if len(next()) != 42 || offset != 7 {
		t.Fatal("CTL-08 shadowed builtin")
	}
}

func TestB25ConditionalEffects(t *testing.T) {
	calls := 0
	reserve := func() bool {
		calls++
		return true
	}
	for _, ready := range []bool{true, false} {
		_ = ready || reserve()
	}
	if calls != 1 {
		t.Fatal("CTL-08 guard")
	}
	var disabled chan bool
	select {
	case disabled <- reserve():
		t.Fatal("impossible send")
	default:
	}
	if calls != 2 {
		t.Fatal("CTL-08 send operand")
	}
}

// A lexical oracle for the fixture. A repository check must also determine
// authored vs generated status and preserve existing build constraints.
func TestB25Octal(t *testing.T) {
	source := []byte("0 00 010 0_640 0o640 0O640 0x10 0b10 0.25 0e3 1_000 \"010\" '\\010' 010i /* 0123 */")
	var s scanner.Scanner
	s.Init(token.NewFileSet().AddFile("example.go", -1, len(source)), source, nil, 0)
	var got []string
	for {
		_, typ, x := s.Scan()
		if typ == token.EOF {
			break
		}
		if typ == token.INT && len(x) > 1 && x[0] == '0' && strings.ContainsRune("01234567_", rune(x[1])) {
			got = append(got, x)
		}
	}
	if s.ErrorCount != 0 || !slices.Equal(got, []string{"00", "010", "0_640"}) {
		t.Fatal("NUM-07 token set", got)
	}
}

// Distinguish a closure capture from a same-spelled local. A separate review
// must catch dummy references and required inputs omitted by the API.
func TestB26Parameters(t *testing.T) {
	src := "package p\n" +
		"func kept(limit int) func(int) bool {return func(n int) bool{return n <= limit}}\n" +
		"func lost(limit int) func(int) bool {return func(limit int) bool{return limit > 0}}\n" +
		"func callback(_ int) {}"
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	if _, err := new(types.Config).Check("p", fs, []*ast.File{f}, &info); err != nil {
		t.Fatal(err)
	}
	var unused []string
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Type.Params == nil || len(fn.Type.Params.List) != 1 || len(fn.Type.Params.List[0].Names) != 1 {
			t.Fatalf("unexpected declaration %T", decl)
		}
		id := fn.Type.Params.List[0].Names[0]
		if id.Name == "_" {
			continue
		}
		used := false
		for _, obj := range info.Uses {
			if info.Defs[id] == obj {
				used = true
			}
		}
		if !used {
			unused = append(unused, fn.Name.Name)
		}
	}
	if !slices.Equal(unused, []string{"lost"}) {
		t.Fatal("API-07 parameter identity", unused)
	}
}

// The transition table doubles as a product trace for a toy intake queue.
// A release packet additionally authenticates the revision and evidence.
type transition struct {
	from, event, to, requirement, symbol, proof string
}

type queue string

func (q queue) step(event string) string {
	switch {
	case q == "open" && event == "close":
		return "drain"
	case q == "drain" && event == "last":
		return "closed"
	default:
		return "denied"
	}
}

func checkQueue(rows []transition) string {
	expected := map[string]string{"open:close": "drain", "drain:last": "closed", "drain:submit": "denied"}
	for _, r := range rows {
		key := r.from + ":" + r.event
		if want, ok := expected[key]; !ok || want != r.to || queue(r.from).step(r.event) != r.to {
			return "DOC-08"
		}
		delete(expected, key)
		if r.requirement != "REQ-17" || r.symbol != "queue.step" || r.proof != "TestB26Queue" {
			return "GOV-09"
		}
	}
	if len(expected) != 0 {
		return "DOC-08"
	}
	return ""
}

func TestB26Queue(t *testing.T) {
	rows := []transition{
		{"open", "close", "drain", "REQ-17", "queue.step", "TestB26Queue"},
		{"drain", "submit", "denied", "REQ-17", "queue.step", "TestB26Queue"},
		{"drain", "last", "closed", "REQ-17", "queue.step", "TestB26Queue"},
	}
	if checkQueue(rows) != "" || checkQueue(rows[:2]) != "DOC-08" {
		t.Fatal("DOC-08 terminal edge")
	}
	rows[0].symbol = "queue.oldStep"
	if checkQueue(rows) != "GOV-09" {
		t.Fatal("GOV-09 stale symbol")
	}
}

// A tiny code generator used on two mutually exclusive targets. Both
// variants must retain a build guard and initialize policy before use.
func scaffold(native bool) string {
	condition := "linux"
	if !native {
		condition = "!linux"
	}
	return "//go:build " + condition + "\n\n" +
		"// Code generated by scaffold. DO NOT EDIT.\n" +
		"package p\n\n" +
		"var selected = register(policy)\n" +
		"var policy = load()\n\n" +
		"func register(v int)int{return v}\n" +
		"func load()int{return 1}\n"
}

func TestB26Scaffold(t *testing.T) {
	for _, guard := range []string{"linux", "!linux"} {
		src, err := format.Source([]byte(scaffold(guard == "linux")))
		if err != nil || !strings.HasPrefix(string(src), "//go:build "+guard+"\n\n") {
			t.Fatal("IMP-06 variant", guard, err)
		}
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, "p.go", src, parser.ParseComments)
		if err != nil || !ast.IsGenerated(f) {
			t.Fatal("IMP-06 generated marker", err)
		}
		var info types.Info
		if _, err := new(types.Config).Check("p", fs, []*ast.File{f}, &info); err != nil {
			t.Fatal(err)
		}
		if len(info.InitOrder) != 2 || info.InitOrder[0].Lhs[0].Name() != "policy" {
			t.Fatal("NAM-06 dependency changed")
		}
	}
}
