// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Both hooks dispatch to an already built executable. Running Go directly
// from a mutable checkout here would also run unreviewed local code.
const hook = "#!/bin/sh\n# SPDX-FileCopyrightText: 2026 FredericCJ\n# SPDX-License-Identifier: MPL-2.0\n\nexec build/bin/gdcsdev "

var interpreter = regexp.MustCompile(`(?im)(?:^|[\s/:;|'"&])(?:python[0-9.]*|pypy[0-9.]*|bash|sh|zsh|dash|perl|ruby|node)(?:$|[\s;|'"])`)

// implementation enforces an inventory, not a general script detector.
// Review workflow and container changes even if the syntactic checks pass.
func implementation(name, mode string, data []byte) error {
	var launcher string
	switch name {
	case ".githooks/commit-msg":
		launcher = "message \"$1\"\n"
	case ".githooks/pre-push":
		launcher = "history\n"
	default:
		ext := strings.ToLower(filepath.Ext(name))
		script := slices.Contains([]string{".py", ".pyc", ".pyw", ".sh", ".bash", ".zsh", ".ps1", ".rb", ".pl", ".bat", ".cmd", ".ts", ".cjs", ".mjs"}, ext)
		if mode == "100755" || bytes.HasPrefix(bytes.TrimSpace(data), []byte("#!")) || script || ext == ".js" && name != "site/static/filter.js" {
			return fmt.Errorf("unapproved implementation %q", name)
		}
		if (strings.HasPrefix(name, ".github/workflows/") || strings.HasPrefix(name, "ci/") || filepath.Base(name) == "Dockerfile") && interpreter.Match(data) {
			return fmt.Errorf("interpreter in %q", name)
		}
		return nil
	}
	if mode != "100755" || string(data) != hook+launcher {
		return fmt.Errorf("unexpected Git launcher %q", name)
	}
	return nil
}

var branch = regexp.MustCompile(`^(feat|fix|docs|test|build|ci|chore|release|hotfix)/[a-z0-9][a-z0-9._-]*$`)

func validateBranch(name string) error {
	if !branch.MatchString(name) {
		return fmt.Errorf("unsupported branch %q", name)
	}
	return nil
}
