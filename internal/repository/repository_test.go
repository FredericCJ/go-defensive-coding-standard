// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func TestMessage(t *testing.T) {
	for _, title := range []string{"feat(cli)!: replace checker", "docs: document evidence", "fix(a/b): restore status"} {
		if err := validateTitle(title); err != nil {
			t.Errorf("rejected %q", title)
		}
	}
	for _, title := range []string{"", "type: unknown", "docs:  space", "fix(): empty scope", "chore:", "refactor: valid\nfix: extra"} {
		if err := validateTitle(title); err == nil {
			t.Errorf("accepted %q", title)
		}
	}
}

func TestPrivate(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("clean.md", []byte("public"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.zip", "secret.PDF", "draft.docx", ".references/x", "a/.references/b", "metadata.json", "identity_inspection.json", "../x"} {
		if err := allowed(name, "100644"); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if err := allowed("link", "120000"); err == nil {
		t.Fatal("accepted symlink")
	}
	privatePrefix := "/mnt/wd-red-" + "6tb-1/"
	for _, staged := range []string{"public", privatePrefix} {
		run := func(_ context.Context, _ []byte, _ string, args ...string) (string, error) {
			switch args[0] {
			case "ls-files":
				return "100644 " + strings.Repeat("a", 40) + " 0\tclean.md\x00", nil
			case "cat-file":
				return staged, nil
			case "check-ignore":
				return "", nil
			default:
				return "", errors.New("unexpected git command")
			}
		}
		err := private(t.Context(), run)
		if (err == nil) != (staged == "public") {
			t.Errorf("unexpected staged scan result %v", err)
		}
	}
}

func TestRulesets(t *testing.T) {
	sets := desired()
	if len(sets) != 5 {
		t.Fatal("missing ruleset")
	}
	seen := map[string]bool{}
	calls := 0
	fake := func(_ context.Context, input []byte, tool string, args ...string) (string, error) {
		calls++
		if tool != "gh" || args[0] != "api" {
			return "", errors.New("unexpected API target")
		}
		method, path := args[4], args[5]
		switch {
		case method == "GET":
			return `[{"name":"Protected history","id":1337},{"name":"Other","id":23}]`, nil
		case method == "PATCH" && path == "repos/"+project, method == "PUT" && strings.HasSuffix(path, "/immutable-releases"):
			return "", nil
		}
		var set ruleset
		if err := checkio.Decode(input, &set); err != nil {
			return "", err
		}
		if seen[set.Name] || set.Enforcement != "active" || set.Bypass == nil || len(set.Rules) == 0 {
			return "", errors.New("invalid ruleset")
		}
		if (len(set.Bypass) > 0) != (set.Name == "Release creation") {
			return "", errors.New("unexpected bypass")
		}
		seen[set.Name] = true
		if set.Name == "Protected history" {
			if method != "PUT" || !strings.HasSuffix(path, "/rulesets/1337") {
				return "", errors.New("did not update named rule")
			}
		} else if method != "POST" || !strings.HasSuffix(path, "/rulesets") {
			return "", errors.New("unexpected ruleset mutation")
		}
		return string(input), nil
	}
	if err := governance(t.Context(), fake, false); err != nil || calls != 0 {
		t.Fatal("preview contacted remote")
	}
	if err := governance(t.Context(), fake, true); err != nil {
		t.Fatal(err)
	}
	if calls != 8 || len(seen) != 5 {
		t.Errorf("unexpected API calls %d", calls)
	}
}

type scenario struct {
	start, head, fail string
	events            []string
}

func (s *scenario) run(_ context.Context, _ []byte, tool string, args ...string) (string, error) {
	cmd := args[0]
	if tool == "gh" && cmd == "pr" {
		cmd = args[1]
	}
	if cmd == "-c" {
		cmd = args[2]
	}
	s.events = append(s.events, cmd)
	if cmd == s.fail {
		return "", errors.New("simulated failure")
	}
	switch cmd {
	case "branch":
		return "main\n", nil
	case "remote":
		return "git@github.com:" + project + ".git", nil
	case "status", "fetch", "merge-base", "verify-commit", "push", "merge":
		return "", nil
	case "checks":
		if s.fail == "stale" {
			s.head = strings.Repeat("c", 40)
		}
		if !slices.Contains(args, "--watch") || !slices.Contains(args, "--required") {
			return "", errors.New("missing check gate")
		}
		return "", nil
	case "rev-parse":
		switch args[1] {
		case "--is-shallow-repository":
			return "false", nil
		case "--verify":
			return s.head, nil
		}
		return s.start, nil
	case "view":
		return fmt.Sprintf(`{"baseRefName":"main","state":"OPEN","isDraft":false,"headRefOid":%q}`, s.head), nil
	case "rev-list":
		return s.head, nil
	case "show":
		signer := fingerprint
		if s.fail == "signer" {
			signer = "untrusted"
		}
		return strings.Join([]string{identity, identity, signer, "G", "feat: sample"}, "\x00"), nil
	default:
		return "", fmt.Errorf("unexpected step %s", cmd)
	}
}

func TestIntegration(t *testing.T) {
	for _, failure := range []string{"", "stale", "signer", "checks", "verify-commit", "fetch", "merge-base", "push"} {
		s := scenario{start: strings.Repeat("a", 40), head: strings.Repeat("b", 40), fail: failure}
		err := integrate(t.Context(), s.run, "101")
		if (err == nil) != (failure == "") || slices.Contains(s.events, "merge") != (failure == "") ||
			slices.Contains(s.events, "push") != (failure == "" || failure == "push") {
			t.Errorf("failure %q: events %v, result %v", failure, s.events, err)
		}
	}
}
