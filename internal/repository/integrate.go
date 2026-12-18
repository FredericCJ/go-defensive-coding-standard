// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func cleanMain(ctx context.Context, run runner) (string, error) {
	branch, err := run(ctx, nil, "git", "branch", "--show-current")
	if err != nil {
		return "", err
	}
	status, err := run(ctx, nil, "git", "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(branch) != "main" || status != "" {
		return "", errors.New("expected a clean main checkout")
	}
	for _, args := range [][]string{{"remote", "get-url", "origin"}, {"remote", "get-url", "--push", "--all", "origin"}} {
		url, readErr := run(ctx, nil, "git", args...)
		if readErr != nil {
			return "", readErr
		}
		canonical := strings.TrimSuffix(strings.TrimSpace(url), ".git")
		if !slices.Contains([]string{"git@github.com:" + project, "https://github.com/" + project, "ssh://git@github.com/" + project}, canonical) {
			return "", errors.New("unexpected origin URL")
		}
	}
	local, err := run(ctx, nil, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	head := strings.TrimSpace(local)
	if !objectID.MatchString(head) {
		return "", errors.New("unexpected HEAD")
	}
	return head, nil
}

func request(ctx context.Context, run runner, number string) (string, error) {
	raw, err := run(ctx, nil, "gh", "pr", "view", number, "--repo", project, "--json", "baseRefName,state,isDraft,headRefOid")
	if err != nil {
		return "", err
	}
	var pr struct {
		BaseRefName, State, HeadRefOid string
		IsDraft                        *bool
	}
	if err = checkio.Decode([]byte(raw), &pr); err != nil {
		return "", err
	}
	if pr.BaseRefName != "main" || pr.State != "OPEN" || pr.IsDraft == nil || *pr.IsDraft || !objectID.MatchString(pr.HeadRefOid) {
		return "", errors.New("expected an open, ready pull request targeting main")
	}
	return pr.HeadRefOid, nil
}

func integrate(ctx context.Context, run runner, number string) error {
	if !regexp.MustCompile(`^[1-9][0-9]{0,17}$`).MatchString(number) {
		return errors.New("expected numeric pull request ID")
	}
	start, err := cleanMain(ctx, run)
	if err != nil {
		return err
	}
	head, err := request(ctx, run, number)
	if err != nil {
		return err
	}
	if _, err = run(ctx, nil, "git", "fetch", "origin", "refs/heads/main:refs/remotes/origin/main", "refs/pull/"+number+"/head"); err != nil {
		return err
	}
	remote, err := run(ctx, nil, "git", "rev-parse", "refs/remotes/origin/main")
	if err != nil {
		return err
	}
	if strings.TrimSpace(remote) != start {
		return errors.New("local main is not current")
	}
	if _, err = run(ctx, nil, "git", "merge-base", "--is-ancestor", start, head); err != nil {
		return err
	}
	if _, err = run(ctx, nil, "gh", "pr", "checks", number, "--repo", project, "--required", "--watch"); err != nil {
		return err
	}
	if err = history(ctx, run, head); err != nil {
		return err
	}
	current, err := cleanMain(ctx, run)
	if err != nil {
		return err
	}
	checked, err := request(ctx, run, number)
	if err != nil {
		return err
	}
	if checked != head || current != start {
		return errors.New("checkout or pull request changed during verification")
	}
	// No force option. A concurrent remote update must never be overwritten.
	if _, err = run(ctx, nil, "git", "push", "origin", head+":refs/heads/main"); err != nil {
		return err
	}
	if _, err = run(ctx, nil, "git", "merge", "--ff-only", head); err != nil {
		return fmt.Errorf("pushed %s but local fast-forward failed: %w", head, err)
	}
	return nil
}
