// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Command gdcscheck checks Go source conventions and memory policy boundaries.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

var checker = &analysis.Analyzer{
	Name: "gdcsboundary",
	Doc:  "check octal spelling, unused inputs, memory mapping and GC controls",
	Run:  run,
}

var adapters, tuning string

func main() {
	checker.Flags.StringVar(&adapters, "adapters", "", "exact external-memory package paths")
	checker.Flags.StringVar(&tuning, "tuning", "", "exact runtime policy package paths")
	singlechecker.Main(checker)
}

func allowed(path, list string) bool {
	for _, pkg := range strings.Split(list, ",") {
		if pkg == path {
			return true
		}
	}
	return false
}

// Only actual input declarations count. A closure may capture a parameter,
// and a nested declaration of the same name may refer to a different object.
func inputs(pass *analysis.Pass, params *ast.FieldList, used map[types.Object]bool) {
	for _, param := range params.List {
		for _, id := range param.Names {
			if id.Name != "_" && !used[pass.TypesInfo.Defs[id]] {
				pass.Reportf(id.Pos(), "API-07 unused parameter %s, review its contract", id.Name)
			}
		}
	}
}

// Source checks apply to the active, handwritten syntax available to analysis.
// Retain the memory checks on generated code too.
func source(pass *analysis.Pass, node ast.Node, used map[types.Object]bool) {
	switch n := node.(type) {
	case *ast.BasicLit:
		if n.Kind == token.INT && len(n.Value) > 1 && n.Value[0] == '0' &&
			strings.ContainsRune("01234567_", rune(n.Value[1])) {
			pass.Reportf(n.Pos(), "NUM-07 implicit octal integer, verify the intended value and use 0o for octal")
		}
	case *ast.FuncDecl:
		if n.Body != nil {
			inputs(pass, n.Type.Params, used)
		}
	case *ast.FuncLit:
		inputs(pass, n.Type.Params, used)
	}
}

// Resolve identifiers by type. This also covers dot imports and function values.
func run(pass *analysis.Pass) (any, error) {
	used := make(map[types.Object]bool)
	for _, obj := range pass.TypesInfo.Uses {
		used[obj] = true
	}
	for _, file := range pass.Files {
		generated := ast.IsGenerated(file)
		ast.Inspect(file, func(node ast.Node) bool {
			if !generated {
				source(pass, node, used)
			}
			id, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
			if !ok || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() {
				return true
			}
			symbol := fn.Pkg().Path() + "." + fn.Name()
			switch symbol {
			case "syscall.Mmap", "syscall.Munmap", "golang.org/x/sys/unix.Mmap", "golang.org/x/sys/unix.Munmap":
				if !allowed(pass.Pkg.Path(), adapters) {
					pass.Reportf(id.Pos(), "MEM-11 %s outside designated adapter", symbol)
				}
			case "runtime.GC", "runtime/debug.FreeOSMemory", "runtime/debug.SetMemoryLimit", "runtime/debug.SetGCPercent":
				if !allowed(pass.Pkg.Path(), tuning) {
					pass.Reportf(id.Pos(), "MEM-14 %s outside reviewed runtime policy", symbol)
				}
			}
			return true
		})
	}
	return nil, nil
}
