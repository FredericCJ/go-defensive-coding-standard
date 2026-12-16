// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"os"
	"testing"
	"testing/fstest"
)

func TestFixtureInventory(t *testing.T) {
	modules := fixtureModules()
	if err := fixtureInventory(os.DirFS("../.."), modules); err != nil {
		t.Fatal(err)
	}
	tree := fstest.MapFS{
		"tests/projects/testdata/go.work": {},
		"tests/sample/go.mod":             {},
		"tests/sample/main.go":            {},
	}
	single := []fixtureModule{{"tests/sample", []string{"main.go"}}}
	if err := fixtureInventory(tree, single); err != nil {
		t.Fatal(err)
	}
	if err := fixtureInventory(tree, append(single, single[0])); err == nil {
		t.Error("accepted duplicate module")
	}
	for _, extra := range []string{"tests/ignored.go", "tests/new/go.mod", "tests/sample/native.c"} {
		tree[extra] = &fstest.MapFile{}
		if err := fixtureInventory(tree, single); err == nil {
			t.Errorf("accepted unreviewed fixture %s", extra)
		}
		delete(tree, extra)
	}
	delete(tree, "tests/sample/main.go")
	if err := fixtureInventory(tree, single); err == nil {
		t.Error("accepted missing fixture")
	}
}

func TestFixtureLint(t *testing.T) {
	const clean = "tests/security/testdata"
	if err := fixtureLint(clean, []lintIssue{}); err != nil {
		t.Fatal(err)
	}
	if err := fixtureLint(clean, nil); err == nil {
		t.Error("accepted missing lint report")
	}
	if err := fixtureLint(contracts, []lintIssue{}); err == nil {
		t.Error("lost negative controls")
	}
	issues := make([]lintIssue, 5)
	for i := range issues {
		issue := &issues[i]
		issue.FromLinter = "govet"
		issue.Text = "nilness: nil dereference in load"
		issue.Pos.Filename = contracts + "/language_test.go"
		issue.Pos.Line = 43
		issue.Pos.Column = 12
	}
	if err := fixtureLint(contracts, issues); err == nil {
		t.Error("accepted the expected count with the wrong diagnostics")
	}
	if err := fixtureLint(clean, issues); err == nil {
		t.Error("accepted findings from another module")
	}
}
