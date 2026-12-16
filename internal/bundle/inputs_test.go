// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"os"
	"strings"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

func TestSourceBinding(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx := t.Context()
	git := func(args ...string) string {
		t.Helper()
		b, err := host.Capture(ctx, "git", args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "--quiet")
	stage := func(content string) {
		t.Helper()
		if err := os.WriteFile("sample", []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		git("add", "sample")
	}
	stage("edition")
	tree := git("write-tree")
	index, err := committedIndex(ctx, tree)
	if err != nil {
		t.Fatal(err)
	}
	mode, _, ok := strings.Cut(string(index), "\t")
	if !ok {
		t.Fatal("missing entry")
	}
	if err = matchBlob(ctx, mode, []byte("edition")); err != nil {
		t.Fatal(err)
	}
	if matchBlob(ctx, mode, []byte("modified")) == nil || matchBlob(ctx, "100644 bad 0", nil) == nil {
		t.Fatal("accepted incorrect bytes or ID")
	}
	stage("pending change")
	if _, err = committedIndex(ctx, tree); err == nil {
		t.Fatal("accepted unpublished staged source")
	}
}
