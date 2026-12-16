// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestPublication(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("docs", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("docs/directives.json", []byte(`{"version":"4.0.0-rc.1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 40)
	t.Setenv("GITHUB_SHA", sha)
	t.Setenv("GITHUB_REPOSITORY", project)
	t.Setenv("GITHUB_REF", "refs/tags/v4.0.0-rc.1")
	for _, bad := range []string{"", "refs/remotes/origin/main", "verify-tag", "api", "release"} {
		run := func(_ context.Context, _ []byte, tool string, args ...string) (string, error) {
			if slices.Contains(args, bad) {
				return "", fmt.Errorf("refused %s", bad)
			}
			if tool == "gh" && args[0] == "api" {
				return sha + " success\n", nil
			}
			return sha, nil
		}
		if (publication(t.Context(), run, false) == nil) != (bad == "" || bad == "release") {
			t.Errorf("release with failed %q", bad)
		}
		if (publication(t.Context(), run, true) == nil) != (bad != "verify-tag" && bad != "release") {
			t.Errorf("pages with failed %q", bad)
		}
	}
}
