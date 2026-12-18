// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// Check the workflow's subject before building a release or deploying a site.
// This command needs only read access. It never creates a tag or release.
func publication(ctx context.Context, run runner, pages bool) error {
	var reg struct{ Version string }
	data, err := checkio.Read("docs/directives.json")
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &reg); err != nil {
		return err
	}
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[1-9][0-9]*)?$`).MatchString(reg.Version) {
		return errors.New("invalid register version")
	}
	tag := "v" + reg.Version
	sha := os.Getenv("GITHUB_SHA")
	if !objectID.MatchString(sha) || os.Getenv("GITHUB_REPOSITORY") != project {
		return errors.New("unexpected workflow subject")
	}
	if !pages && os.Getenv("GITHUB_REF") != "refs/tags/"+tag {
		return errors.New("tag and edition differ")
	}
	refs := []string{"HEAD", "refs/tags/" + tag + "^{commit}"}
	if !pages {
		refs = append(refs, "refs/remotes/origin/main")
	}
	for _, ref := range refs {
		actual, e := run(ctx, nil, "git", "rev-parse", "--verify", ref)
		if e != nil {
			return e
		}
		if strings.TrimSpace(actual) != sha {
			return errors.New("unexpected revision for " + ref)
		}
	}
	policy, err := filepath.Abs(".github/allowed_signers")
	if err != nil {
		return err
	}
	if _, err = run(ctx, nil, "git", "-c", "gpg.ssh.allowedSignersFile="+policy, "verify-tag", tag); err != nil {
		return err
	}
	if pages {
		_, err = run(ctx, nil, "gh", "release", "verify", tag, "--repo", project)
		return err
	}
	endpoint := "repos/" + project + "/actions/workflows/check.yml/runs?branch=main&event=push&head_sha=" + sha + "&per_page=1"
	result, err := run(ctx, nil, "gh", "api", endpoint, "--jq", `.workflow_runs[0] | [.head_sha,.conclusion] | join(" ")`)
	if err != nil {
		return err
	}
	if strings.TrimSpace(result) != sha+" success" {
		return errors.New("latest main verification missing or unsuccessful")
	}
	return nil
}
