// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMixedInventory(t *testing.T) {
	j := job{root: t.TempDir(), compiler: "1.26.12"}
	j.pins.Go = []string{"1.26.12", "1.27.5"}
	nested := filepath.Join(j.root, "tool")
	if err := os.Mkdir(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	mods := map[string]*module{}
	for dir, lang := range map[string]string{j.root: "1.26.0", nested: "1.27.0"} {
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.org/sample\n\ngo "+lang+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		m, err := j.moduleInfo(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}
		mods[dir] = m
	}
	if mods[nested].formatter != "1.27.5" || mods[j.root].formatter != "1.26.12" {
		t.Fatal("incorrect formatter selection")
	}
	if _, err := j.selectedModules(mods); err == nil {
		t.Fatal("old compiler selected new module")
	}
	j.opts.modules = []string{"."}
	selected, err := j.selectedModules(mods)
	if err != nil || len(mods) != 2 || len(selected) != 1 || selected[j.root] != mods[j.root] {
		t.Fatalf("module selection: %v %v", selected, err)
	}
	j.opts.modules = nil
	j.compiler = "1.27.5"
	if _, err = j.selectedModules(mods); err != nil {
		t.Fatal(err)
	}
	mods[nested].language = "1.27.6"
	if _, err = j.selectedModules(mods); err == nil {
		t.Fatal("accepted a higher patch minimum")
	}
}

func TestGoStages(t *testing.T) {
	const start = `{"Package":"demo","Action":"start"}`
	const success = `{"Package":"demo","Action":"pass"}`
	const fail = `{"Package":"demo","Action":"fail"}`
	const skipped = `{"Package":"demo","Test":"TestValue","Action":"skip"}`
	const failed = `{"Package":"demo","Test":"TestValue/sub","Action":"fail"}`
	const rejected = `{"ImportPath":"demo","Action":"build-fail"}`
	for _, tc := range []struct {
		name, events, status      string
		full, incomplete, finding bool
		err                       error
	}{
		{"test", start + skipped + success, "skipped", false, false, false, nil},
		{"test", start + skipped + success, "skipped", true, true, false, nil},
		{"test", start + `{"Package":"demo","Action":"skip"}`, "no-tests", true, false, false, nil},
		{"test", start + failed + fail, "failed-test", false, true, true, nil},
		{"test", start + failed, "interrupted", false, true, true, context.Canceled},
		{"test", start + fail, "unattributed", false, true, false, nil},
		{"test", start + `{"Package":"demo","Action":"output","Output":"panic: test timed out after 1s"}` + fail, "timeout", false, true, false, nil},
		{"test", start, "timeout", false, true, false, context.DeadlineExceeded},
		{"test", "invalid", "unattributed", false, true, false, nil},
		{"build", rejected, "build-rejected", false, true, true, nil},
		{"build", "", "passed", false, false, false, nil},
	} {
		s := stage{Name: tc.name}
		parseErr := s.events(tc.events)
		incomplete, err := s.outcome(tc.err, parseErr, tc.full)
		var f *finding
		if s.Status != tc.status || incomplete != tc.incomplete || errors.As(err, &f) != tc.finding || (err != nil) != (incomplete || tc.finding) {
			t.Errorf("stage %+v produced %+v, incomplete=%t error=%v", tc, s, incomplete, err)
		}
	}
}
