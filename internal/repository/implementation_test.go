// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import "testing"

func TestImplementation(t *testing.T) {
	for _, item := range []struct {
		name, mode, data string
		valid            bool
	}{
		{".githooks/pre-push", "100755", hook + "history\n", true},
		{".githooks/pre-push", "100755", hook + "history\nexit 0\n", false},
		{"ci/unknown", "100644", "#!/bin/sh\n", false},
		{"ci/build.py", "100644", "", false},
		{".github/workflows/test.yml", "100644", "run: python3.13 some_file", false},
		{"Dockerfile", "100644", "RUN /bin/sh -c foo", false},
		{"docs/guide.md", "100644", "The previous Python code", true},
		{"site/static/filter.js", "100644", "", true},
		{"tests/runner.js", "100644", "", false},
		{"ci/main", "100755", "", false},
	} {
		if (implementation(item.name, item.mode, []byte(item.data)) == nil) != item.valid {
			t.Errorf("unexpected result for %s", item.name)
		}
	}
	if validateBranch("release/4.0.0-rc.1") != nil || validateBranch("feat/../private") == nil {
		t.Error("branch policy")
	}
}
