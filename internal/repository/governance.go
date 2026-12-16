// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

type object = map[string]any

type ruleset struct {
	Name        string   `json:"name"`
	Target      string   `json:"target"`
	Enforcement string   `json:"enforcement"`
	Bypass      []object `json:"bypass_actors"`
	Conditions  object   `json:"conditions"`
	Rules       []object `json:"rules"`
}

func desired() []ruleset {
	branches := []string{"~DEFAULT_BRANCH", "refs/heads/release/**"}
	tags := []string{"refs/tags/v*"}
	set := func(name, target string, refs []string, rules ...object) ruleset {
		return ruleset{Name: name, Target: target, Enforcement: "active", Bypass: []object{},
			Conditions: object{"ref_name": object{"include": refs, "exclude": []string{}}}, Rules: rules}
	}
	status := object{"type": "required_status_checks", "parameters": object{
		"strict_required_status_checks_policy": true,
		"do_not_enforce_on_create":             true,
		"required_status_checks":               []object{{"context": "CI result", "integration_id": 15368}},
	}}
	pull := object{"type": "pull_request", "parameters": object{
		"required_approving_review_count": 0, "dismiss_stale_reviews_on_push": false,
		"require_code_owner_review": false, "require_last_push_approval": false,
		"required_review_thread_resolution": true, "allowed_merge_methods": []string{"rebase"},
	}}
	create := set("Release creation", "tag", tags, object{"type": "creation"})
	create.Bypass = []object{{"actor_id": 5, "actor_type": "RepositoryRole", "bypass_mode": "always"}}
	return []ruleset{
		set("Verified signatures", "branch", []string{"~ALL"}, object{"type": "required_signatures"}),
		set("Protected history", "branch", branches, object{"type": "deletion"}, object{"type": "non_fast_forward"}, object{"type": "required_linear_history"}, status),
		set("Pull requests", "branch", branches, pull),
		create,
		set("Immutable tags", "tag", tags, object{"type": "update"}, object{"type": "deletion"}),
	}
}

func api(ctx context.Context, run runner, method, path string, payload any) (string, error) {
	args := []string{"api", "--hostname", "github.com", "-X", method, "repos/" + project + path}
	var data []byte
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return "", err
		}
		data = raw
		args = append(args, "--input", "-")
	}
	return run(ctx, data, "gh", args...)
}

func governance(ctx context.Context, run runner, apply bool) error {
	settings := object{"delete_branch_on_merge": true, "allow_merge_commit": false,
		"allow_rebase_merge": true, "allow_squash_merge": false, "allow_auto_merge": false,
		"has_wiki": false, "homepage": "https://fredericcj.github.io/go-defensive-coding-standard/"}
	all := desired()
	if !apply {
		preview := object{"repository": project, "settings": settings, "immutableReleases": true, "rulesets": all}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(preview)
	}
	return reconcile(ctx, run, settings, all)
}

func reconcile(ctx context.Context, run runner, settings object, all []ruleset) error {
	raw, err := api(ctx, run, "GET", "/rulesets?per_page=100&includes_parents=false", nil)
	if err != nil {
		return err
	}
	var listed []object
	if err = checkio.Decode([]byte(raw), &listed); err != nil {
		return err
	}
	if listed == nil || len(listed) >= 100 {
		return errors.New("incomplete ruleset inventory")
	}
	byName := make(map[string]string)
	for _, item := range listed {
		name, ok := item["name"].(string)
		id, valid := item["id"].(json.Number)
		num, parseErr := strconv.ParseInt(id.String(), 10, 64)
		if !ok || !valid || parseErr != nil || num <= 0 || name == "" || byName[name] != "" {
			return errors.New("invalid or ambiguous ruleset identity")
		}
		byName[name] = id.String()
	}
	if _, err = api(ctx, run, "PATCH", "", settings); err != nil {
		return err
	}
	if _, err = api(ctx, run, "PUT", "/immutable-releases", nil); err != nil {
		return err
	}
	for _, set := range all {
		method, path := "POST", "/rulesets"
		if id := byName[set.Name]; id != "" {
			method, path = "PUT", "/rulesets/"+id
		}
		response, requestErr := api(ctx, run, method, path, set)
		if requestErr != nil {
			return requestErr
		}
		var applied object
		if err = checkio.Decode([]byte(response), &applied); err != nil {
			return err
		}
		if applied["name"] != set.Name || applied["target"] != set.Target || applied["enforcement"] != "active" {
			return fmt.Errorf("unexpected applied ruleset %s", set.Name)
		}
		if _, err = fmt.Println(set.Name, applied["id"]); err != nil {
			return err
		}
	}
	return nil
}
