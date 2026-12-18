// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// A plan is protected independently of the evidence directory. Each variant
// has its own target, capability set, expected context and attested jobs.
type matrix struct {
	folder, digest, policy, edition, reviewer, revision string
	start, end, now                                     time.Time
	trust                                               Trust
}

type variant struct {
	id, target, artifact, environment, configuration string
	capabilities, claims, required                   []string
	jobs                                             object
}

type disposition struct {
	Plan     string              `json:"plan"`
	Revision string              `json:"revision"`
	Edition  string              `json:"edition"`
	Results  map[string]string   `json:"results"`
	Coverage map[string][]string `json:"coverage"`
	Findings []string            `json:"findings"`
	Gaps     []string            `json:"gaps"`
	Status   string              `json:"status"`
}

func validHash(s string) bool {
	return regexp.MustCompile("^[a-f0-9]{64}$").MatchString(s) && strings.Trim(s, "0") != ""
}

func parseDocument(data []byte, keys ...string) (object, error) {
	var doc object
	if len(data) > 1<<20 {
		return nil, errors.New("release document exceeds 1 MiB")
	}
	if err := checkio.Decode(data, &doc); err != nil {
		return nil, err
	}
	return fields(doc, keys, nil)
}

// Aggregate reconciles signed release evidence and emits a deterministic
// decision. The preparation mode cannot authorize distribution.
func Aggregate(ctx context.Context, args []string) (int, error) {
	opts := flag.NewFlagSet("aggregate", flag.ContinueOnError)
	policy := opts.String("trust-policy", "", "independent public key policy")
	folder := opts.String("evidence-dir", "", "immutable release evidence directory")
	expected := opts.String("plan-sha256", "", "independently approved plan digest")
	prepare := opts.Bool("prepare", false, "emit decision for countersigning only")
	if err := opts.Parse(args); err != nil {
		return 2, err
	}
	if opts.NArg() != 0 || *policy == "" || *folder == "" || !validHash(*expected) {
		return 2, errors.New("require --trust-policy, --evidence-dir and --plan-sha256")
	}
	trust, digest, err := Policy(*policy)
	if err != nil {
		return 2, err
	}
	var register object
	if err = checkio.Load(filepath.Join(checkio.Home(), "docs/directives.json"), &register); err != nil {
		return 2, err
	}
	m := matrix{folder: *folder, digest: *expected, policy: digest, trust: trust, edition: text(register["version"]), now: time.Now().UTC()}
	return m.evaluate(ctx, os.Stdout, *prepare)
}

func (m *matrix) plan(ctx context.Context) ([]variant, error) {
	raw, err := contained(m.folder, "plan.json")
	if err != nil {
		return nil, err
	}
	if checkio.Sum(raw) != m.digest {
		return nil, errors.New("release plan digest mismatch")
	}
	doc, err := parseDocument(raw, "version", "standard", "policy", "reviewer", "revision", "start", "expires", "variants")
	if err != nil {
		return nil, err
	}
	m.reviewer = text(doc["reviewer"])
	m.revision = text(doc["revision"])
	if integer(doc["version"]) != 5 || !strings.HasPrefix(m.edition, "5.") || text(doc["standard"]) != m.edition || text(doc["policy"]) != m.policy ||
		!regexp.MustCompile("^([0-9a-f]{40}|[0-9a-f]{64})$").MatchString(m.revision) || strings.Trim(m.revision, "0") == "" {
		return nil, errors.New("wrong edition, revision or trust policy")
	}
	for _, owner := range m.trust.Owners {
		if strings.EqualFold(owner, m.reviewer) {
			return nil, errors.New("plan reviewer cannot be a project owner")
		}
	}
	if err = verify(ctx, m.folder, "plan.json.sig", raw, m.reviewer, m.trust.Reviewers, "gdcs-plan"); err != nil {
		return nil, err
	}
	m.start, err = time.Parse(time.RFC3339, text(doc["start"]))
	if err != nil {
		return nil, err
	}
	m.end, err = time.Parse(time.RFC3339, text(doc["expires"]))
	if err != nil || m.now.Before(m.start) || !m.now.Before(m.end) {
		return nil, errors.New("release plan outside validity window")
	}
	rows, ok := doc["variants"].([]any)
	if !ok || len(rows) < 1 || len(rows) > 64 {
		return nil, errors.New("expected 1 to 64 release variants")
	}
	seen := map[string]bool{}
	out := make([]variant, 0, len(rows))
	for i, row := range rows {
		v, parseErr := m.variant(row)
		if parseErr != nil {
			return nil, fmt.Errorf("variant %d: %w", i, parseErr)
		}
		if seen[v.id] || seen[v.configuration] {
			return nil, errors.New("duplicate variant or configuration")
		}
		seen[v.id] = true
		seen[v.configuration] = true
		out = append(out, v)
	}
	return out, nil
}

func (m *matrix) variant(value any) (variant, error) {
	var v variant
	a, err := fields(value, []string{"id", "role", "target", "subject", "environment", "configuration", "capabilities", "claims", "jobs"}, nil)
	if err != nil {
		return v, err
	}
	v.id = text(a["id"])
	v.target = text(a["target"])
	v.artifact = text(a["subject"])
	v.environment = text(a["environment"])
	v.configuration = text(a["configuration"])
	if !regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$").MatchString(v.id) || !regexp.MustCompile("^[a-z0-9]+/[a-z0-9]+$").MatchString(v.target) ||
		!validHash(v.artifact) || !validHash(v.environment) || !validHash(v.configuration) {
		return v, errors.New("invalid variant identity or input digest")
	}
	role := text(a["role"])
	if !slices.Contains([]string{"library", "command", "service", "worker"}, role) {
		return v, errors.New("unknown product role")
	}
	v.capabilities, err = list(a["capabilities"])
	if err != nil {
		return v, err
	}
	if role == "service" && !slices.Contains(v.capabilities, "network-service") {
		return v, errors.New("service missing network-service capability")
	}
	v.required, err = coverage(v.capabilities)
	if err != nil {
		return v, err
	}
	v.claims, err = list(a["claims"])
	if err != nil {
		return v, err
	}
	purposes := []string{"configuration", "execution", "review"}
	for _, claim := range v.claims {
		if !slices.Contains([]string{"integrity", "readiness", "attainment"}, claim) || (claim != "integrity" && role != "service" && role != "worker") {
			return v, errors.New("invalid claim for role")
		}
		purposes = append(purposes, claim)
	}
	if slices.Contains(v.claims, "attainment") && !slices.Contains(v.claims, "readiness") {
		return v, errors.New("attainment requires readiness")
	}
	jobs, ok := a["jobs"].(object)
	if !ok {
		return v, errors.New("invalid job plan")
	}
	if _, found := jobs["race"]; found {
		purposes = append(purposes, "race")
	} else {
		purposes = append(purposes, "race-review")
	}
	v.jobs, err = fields(jobs, purposes, nil)
	if err != nil {
		return v, err
	}
	for _, name := range v.jobs {
		runner := text(name)
		if m.trust.Runners[runner] == "" || strings.EqualFold(runner, m.reviewer) {
			return v, errors.New("untrusted or overlapping runner")
		}
	}
	return v, nil
}

func capabilityProfile(name string) string {
	return map[string]string{"network-service": "service", "native-memory": "external-memory", "constrained": "memory-sensitive", "distribution": "distribution", "open-source": "open-source"}[name]
}

func coverage(capabilities []string) ([]string, error) {
	scopes := []string{"baseline"}
	additions := map[string][]string{
		"state": {"SEC-10"}, "replay": {"SEC-10"}, "sensitive-data": {"SEC-11"},
		"protected-api": {"SEC-09"}, "identity": {"SEC-07", "SEC-08"}, "provider": {"SEC-14"},
		"audit": {"SEC-12"}, "file-release": {"SEC-13"}, "media": {"NET-09"},
	}
	extras := []string{}
	for _, capability := range capabilities {
		if selected := capabilityProfile(capability); selected != "" {
			scopes = append(scopes, selected)
		} else {
			ids, ok := additions[capability]
			if !ok {
				return nil, fmt.Errorf("unknown capability %q", capability)
			}
			extras = append(extras, ids...)
		}
	}
	rules, err := activeRules(scopes)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.Level != "Advisory" {
			extras = append(extras, r.ID)
		}
	}
	slices.Sort(extras)
	return slices.Compact(extras), nil
}

func (m *matrix) evaluate(ctx context.Context, out io.Writer, prepare bool) (int, error) {
	variants, err := m.plan(ctx)
	if err != nil {
		return 2, err
	}
	d := disposition{Plan: m.digest, Revision: m.revision, Edition: m.edition, Results: map[string]string{}, Coverage: map[string][]string{}, Findings: []string{}, Gaps: []string{}}
	for _, v := range variants {
		d.Coverage[v.id] = v.required
		for purpose, identity := range v.jobs {
			key := v.id + "." + purpose
			if jobErr := m.result(ctx, &d, v, key, purpose, text(identity)); jobErr != nil {
				d.Gaps = append(d.Gaps, key+": "+jobErr.Error())
			}
		}
	}
	slices.Sort(d.Findings)
	slices.Sort(d.Gaps)
	code := 0
	d.Status = "eligible"
	if len(d.Findings) > 0 {
		code = 1
		d.Status = "findings"
	} else if len(d.Gaps) > 0 {
		code = 2
		d.Status = "incomplete"
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return 2, err
	}
	raw = append(raw, '\n')
	if code == 0 && !prepare {
		if err = verify(ctx, m.folder, "decision.json.sig", raw, m.reviewer, m.trust.Reviewers, "gdcs-release"); err != nil {
			return 2, err
		}
	}
	if n, writeErr := out.Write(raw); writeErr != nil || n != len(raw) {
		return 2, errors.Join(writeErr, io.ErrShortWrite)
	}
	return code, nil
}
