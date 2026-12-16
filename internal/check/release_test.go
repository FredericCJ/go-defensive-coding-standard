// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

func TestCompleteIndex(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".git")
	j := job{run: checkio.Runner{
		Dir: root, Extra: []string{"GIT_DIR=" + dir, "GIT_WORK_TREE=" + root,
			"GIT_INDEX_FILE=" + filepath.Join(dir, "index"), "GIT_CONFIG_GLOBAL=" + os.DevNull,
			"GIT_CONFIG_NOSYSTEM=1"},
	}}
	git := func(args ...string) {
		t.Helper()
		if _, err := j.run.Output(t.Context(), "git", args...); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	if err := j.completeIndex(t.Context()); err == nil {
		t.Fatal("accepted empty index")
	}
	const name = "example sample.go"
	if err := os.WriteFile(filepath.Join(root, name), []byte("package sample\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "--", name)
	for _, flag := range []string{"skip-worktree", "assume-unchanged"} {
		if err := j.completeIndex(t.Context()); err != nil {
			t.Fatal(err)
		}
		git("update-index", "--"+flag, "--", name)
		if err := j.completeIndex(t.Context()); err == nil || !strings.Contains(err.Error(), flag) {
			t.Fatalf("index with %s returned %v", flag, err)
		}
		git("update-index", "--no-"+flag, "--", name)
	}
}

func TestConformityOutputSeparation(t *testing.T) {
	base := t.TempDir()
	workspace := filepath.Join(base, "project")
	proof := filepath.Join(base, "proof")
	alias := filepath.Join(base, "alias")
	policy := filepath.Join(base, "policy")
	subject := filepath.Join(base, "subject")
	for _, dir := range []string{workspace, proof} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{policy, subject} {
		if err := os.WriteFile(file, []byte("synthetic"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(proof, alias); err != nil {
		t.Fatal(err)
	}
	t.Chdir(workspace)
	t.Setenv("GIT_CEILING_DIRECTORIES", base)
	run := func(path string) error {
		t.Helper()
		code, err := Run(t.Context(), []string{"--conformity", "--trust-policy", policy, "--subject", subject, "--evidence-dir", proof, "--report-dir", path})
		if code != 2 || err == nil {
			t.Fatalf("expected incomplete run, got %d, %v", code, err)
		}
		return err
	}
	for _, path := range []string{proof, alias, filepath.Join(alias, "missing", "nested"), "local-output", "."} {
		if err := run(path); !strings.Contains(err.Error(), "distinct") {
			t.Fatalf("expected disjoint path check on %q, got %v", path, err)
		}
		for _, dir := range []string{proof, workspace} {
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 0 {
				t.Fatalf("rejected output modified %q: %v %v", dir, files, err)
			}
		}
	}
	// A fresh external destination still records a normal setup failure.
	output := filepath.Join(base, "external", "out")
	if err := run(output); strings.Contains(err.Error(), "distinct") {
		t.Fatal(err)
	}
	var summary map[string]any
	if err := checkio.Load(filepath.Join(output, "summary.json"), &summary); err != nil || summary["status"] != "incomplete" {
		t.Fatalf("missing incomplete report %v: %v", summary, err)
	}
}
