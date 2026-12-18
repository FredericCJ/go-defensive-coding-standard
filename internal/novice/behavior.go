// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package novice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const testName = "TestStudentAnswer"

type observation struct {
	started, failed, passed, witness, invalid, broken bool
	terminal                                          string
	text                                              string
}

// A named, deliberately observed runtime failure can be the contract violation.
// Other panics are bugs in the experiment and cannot count as detections.
func panicText(id string) string {
	switch id {
	case "API-02":
		return "index out of range [0] with length 0"
	case "ERR-02":
		return "interface conversion: interface {} is string, not int"
	case "DAT-07":
		return "comparing uncomparable type []int"
	case "H05":
		return "assignment to entry in nil map"
	case "H09":
		return "hash of unhashable type: []uint8"
	default:
		return ""
	}
}

const channels = `func lenClosed(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}
`

// One test package per side prevents a leaked goroutine, mutated global or
// panic from contaminating a neighboring test. Only the excerpt changes.
func source(c Case, excerpt string) ([]byte, error) {
	body := strings.Replace(c.Setup, "@", excerpt, 1)
	declarations := ""
	if c.ID == "API-05" {
		declarations = "type score int\n" + excerpt + "\n"
	}
	if c.ID == "RES-05" {
		declarations = sqlDriver
	}
	imports := []string{"testing"}
	for name := range strings.FieldsSeq(c.Imports) {
		if strings.Contains(excerpt+body+c.Check, filepath.Base(name)+".") {
			imports = append(imports, name)
		}
	}
	message := "contract " + c.ID
	guard := ""
	if prefix := panicText(c.ID); prefix != "" {
		imports = append(imports, "runtime", "strings")
		guard = fmt.Sprintf(`defer func() {
			if fault:=recover(); fault!=nil {
				problem,ok:=fault.(runtime.Error)
				if !ok || !strings.Contains(problem.Error(),%q){ panic(fault) }
				t.Fatal(%q)
			}
		}()`, prefix, message)
	}
	function := guard + "\n" + body + "\nif !(" + c.Check + ") {t.Fatal(" + strconv.Quote(message) + ")}\n"
	if strings.Contains(body, "synctest.") {
		function = "synctest.Test(t,func(t *testing.T){\n" + function + "})"
		declarations += channels
	}
	slices.Sort(imports)
	file := "package exercise\n"
	for _, pkg := range imports {
		file += "import " + strconv.Quote(pkg) + "\n"
	}
	file += declarations + "\nfunc " + testName + "(t *testing.T){\n" + function + "\n}\n"
	return format.Source([]byte(file))
}

func (o *observation) status(negative bool) string {
	switch {
	case o.broken:
		return "inconclusive"
	case o.invalid:
		return "invalid"
	case o.terminal == "pass" && o.started && o.passed && !o.witness && !o.failed:
		if negative {
			return "survived"
		}
		return "passed"
	case o.terminal == "fail" && o.started && o.failed && !o.passed && o.witness:
		if negative {
			return "killed"
		}
		return "false-positive"
	default:
		return "inconclusive"
	}
}

type arm struct {
	id       string
	pos      int
	negative bool
	data     observation
}

func events(log string, arms map[string]*arm) error {
	for line := range strings.Lines(log) {
		var e struct{ Test, Package, Action, Output, FailedBuild string }
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return err
		}
		if strings.HasPrefix(e.Action, "build-") {
			continue
		}
		side, ok := arms[e.Package]
		if !ok || e.Test != "" && e.Test != testName {
			return fmt.Errorf("unexpected test event %s %s", e.Package, e.Test)
		}
		o := &side.data
		if e.FailedBuild != "" {
			o.invalid = true
		}
		if o.terminal != "" || strings.Contains(e.Output, "DATA RACE") || strings.HasPrefix(e.Output, "panic: ") {
			o.broken = true
		}
		if len(o.text) < 1024 {
			o.text += e.Output
		}
		if e.Test == "" {
			switch e.Action {
			case "pass", "fail", "skip":

				o.terminal = e.Action
			}
			continue
		}
		switch e.Action {
		case "run":
			if o.started {
				o.broken = true
			}
			o.started = true
		case "output":
			if strings.HasPrefix(strings.TrimSpace(e.Output), "answer_test.go:") && strings.HasSuffix(strings.TrimSpace(e.Output), ": contract "+side.id) {
				if o.witness || !o.started || o.failed || o.passed {
					o.broken = true
				}
				o.witness = true
			}
		case "pass":
			if !o.started || o.passed {
				o.broken = true
			}
			o.passed = true
		case "fail":
			if !o.started || o.failed {
				o.broken = true
			}
			o.failed = true
		case "skip":
			o.broken = true
		}
	}
	return nil
}

func behavior(ctx context.Context, root *os.Root, cases []Case, results []Outcome) error {
	const dir = "behavior"
	if err := root.Mkdir(dir, 0o700); err != nil {
		return err
	}
	if err := root.WriteFile(dir+"/go.mod", []byte("module lesson.local\n\ngo 1.26.0\n"), 0o600); err != nil {
		return err
	}
	arms := map[string]*arm{}
	var issues error
	for i, c := range cases {
		if c.Mode != "behavior" {
			continue
		}
		results[i].Witness = testName + ": contract " + c.ID
		for side, snippet := range []string{c.Good, c.Bad} {
			name := fmt.Sprintf("p%d_%d", i, side)
			item := &arm{id: c.ID, pos: i, negative: side != 0}
			arms["lesson.local/"+name] = item
			data, err := source(c, snippet)
			if err != nil {
				item.data.invalid = true
				issues = errors.Join(issues, fmt.Errorf("%s parse: %w", c.ID, err))
				continue
			}
			if err = root.Mkdir(dir+"/"+name, 0o700); err != nil {
				return errors.Join(issues, err)
			}
			if err = root.WriteFile(dir+"/"+name+"/answer_test.go", data, 0o600); err != nil {
				return errors.Join(issues, err)
			}
		}
	}
	if len(arms) == 0 {
		return issues
	}
	log, status, runErr := invoke(ctx, filepath.Join(root.Name(), dir), "", "go", "test", "-json", "-race", "-count=1", "-timeout=20s", "./...")
	issues = errors.Join(issues, runErr, events(log, arms))
	if status != 1 || strings.Contains(log, "DATA RACE") {
		issues = errors.Join(issues, fmt.Errorf("unexpected behavioral run (exit %d)", status))
	}
	for _, name := range slices.Sorted(maps.Keys(arms)) {
		v := arms[name]
		state := v.data.status(v.negative)
		if v.negative {
			results[v.pos].Mutant = state
		} else {
			results[v.pos].Control = state
		}
		if state != "passed" && state != "killed" {
			issues = errors.Join(issues, fmt.Errorf("%s %s %s: %.512s", v.id, name, state, v.data.text))
		}
	}
	return issues
}

// A second undrained row keeps a real database/sql connection in use.
const sqlDriver = `
import "database/sql/driver"
import "io"
import "context"

type fake struct{}
func (f fake)Driver()driver.Driver{return f}
func (f fake)Connect(context.Context)(driver.Conn,error){return f,nil}
func (f fake)Open(string)(driver.Conn,error){return f,nil}
func (fake)Close()error{return nil}
func (fake)Begin()(driver.Tx,error){return nil,driver.ErrSkip}
func (fake)Prepare(string)(driver.Stmt,error){return nil,driver.ErrSkip}
func (fake)QueryContext(context.Context,string,[]driver.NamedValue)(driver.Rows,error){return new(cursor),nil}
type cursor struct{ n int }
func (*cursor)Columns()[]string{return []string{"id"}}
func (*cursor)Close()error{return nil}
func (r *cursor)Next(dest []driver.Value)error{
	if r.n>=2{return io.EOF}
	r.n++
	dest[0]=int64(r.n)
	return nil
}
`
