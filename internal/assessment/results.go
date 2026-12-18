// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// Verify the identity, subject and freshness before counting a finding.
// A trusted negative observation survives a later coverage or attachment gap.
func (m *matrix) result(ctx context.Context, d *disposition, v variant, key, purpose, runner string) error {
	raw, err := contained(m.folder, key+".json")
	if err != nil {
		return errors.New("missing or unreadable statement")
	}
	if err = verify(ctx, m.folder, key+".json.sig", raw, runner, m.trust.Runners, "gdcs-job"); err != nil {
		return errors.New("untrusted job statement")
	}
	row, err := parseDocument(raw, "plan", "job", "subject", "target", "environment", "observed", "evidence", "status", "reason")
	if err != nil {
		return err
	}
	if text(row["plan"]) != m.digest || text(row["job"]) != key || text(row["subject"]) != v.artifact ||
		text(row["target"]) != v.target || text(row["environment"]) != v.environment {
		return errors.New("job scope mismatch")
	}
	observed, err := time.Parse(time.RFC3339, text(row["observed"]))
	if err != nil || observed.Before(m.start) || observed.After(m.now) || !observed.Before(m.end) {
		return errors.New("observation outside plan interval")
	}
	reason := text(row["reason"])
	if reason == "" || len(reason) > 512 {
		return errors.New("missing or excessive disposition reason")
	}
	switch text(row["status"]) {
	case "failed":
		d.Findings = append(d.Findings, key+": "+reason)
	case "incomplete":
		d.Gaps = append(d.Gaps, key+": "+reason)
	case "passed":
		// A positive statement still requires a bound observation.
	default:
		return errors.New("unknown job status")
	}
	d.Results[key] = checkio.Sum(raw)
	proof, err := contained(m.folder, key+".proof")
	if err != nil || len(proof) == 0 || checkio.Sum(proof) != text(row["evidence"]) {
		return errors.New("missing or mismatched observation")
	}
	if purpose == "configuration" {
		return m.configuration(proof, v, key, d)
	}
	if purpose == "review" {
		doc, decodeErr := parseDocument(proof, "coverage", "arguments", "attempts")
		if decodeErr != nil {
			return decodeErr
		}
		ids, listErr := list(doc["coverage"])
		slices.Sort(ids)
		if listErr != nil || !slices.Equal(ids, v.required) || !validHash(text(doc["arguments"])) || !validHash(text(doc["attempts"])) {
			return errors.New("unreconciled review scope or attempt ledger")
		}
	}
	return nil
}

func (m *matrix) configuration(data []byte, v variant, key string, d *disposition) error {
	var report object
	if err := checkio.Decode(data, &report); err != nil {
		return err
	}
	contextData, ok := report["context"].(object)
	if !ok || !completeContext(contextData) || text(contextData["revision"]) != m.revision || text(contextData["subject"]) != v.artifact ||
		text(contextData["standard"]) != m.edition || text(contextData["policy"]) != m.policy || text(contextData["target"]) != v.target {
		return errors.New("wrong configuration subject")
	}
	wire, err := json.Marshal(contextData)
	if err != nil || checkio.Sum(wire) != v.configuration {
		return errors.New("configuration fingerprint mismatch")
	}
	failed, err := list(report["findings"])
	if err != nil {
		return err
	}
	for _, id := range failed {
		d.Findings = append(d.Findings, key+": "+id)
	}
	missing, err := list(report["missing"])
	if err != nil {
		return err
	}
	for _, id := range missing {
		d.Gaps = append(d.Gaps, key+": "+id)
	}
	gaps, valid := report["gaps"].([]any)
	if !valid || len(gaps) > 0 || report["complete"] != true {
		d.Gaps = append(d.Gaps, key+": incomplete configuration evidence")
	}
	if len(failed) > 0 || len(missing) > 0 {
		return nil
	}
	if text(report["status"]) != "passed" || !validHash(text(report["packet"])) {
		return errors.New("configuration is not a passing assessment")
	}
	if _, err = fields(report, []string{"context", "decisions", "complete", "packet", "findings", "missing", "gaps", "status", "workloads", "reverseTrace"}, nil); err != nil {
		return err
	}
	for _, name := range []string{"workloads", "reverseTrace"} {
		if _, present := report[name].(object); !present {
			return fmt.Errorf("missing %s record", name)
		}
	}
	decisions, ok := report["decisions"].(object)
	if !ok {
		return errors.New("missing configuration decisions")
	}
	return v.checkDecisions(decisions)
}

// Supplemental responsibilities can be satisfied in a signed capability
// review. Whole selected profiles still require configuration decisions.
func (v variant) checkDecisions(decisions object) error {
	profileSet := []string{"baseline"}
	for _, capability := range v.capabilities {
		if selected := capabilityProfile(capability); selected != "" {
			profileSet = append(profileSet, selected)
		}
	}
	rules, err := activeRules(profileSet)
	if err != nil {
		return err
	}
	if len(decisions) != len(rules) {
		return errors.New("wrong configuration profile population")
	}
	for _, rule := range rules {
		switch text(decisions[rule.ID]) {
		case "verified":
			continue
		case "advisory", "failed":
			if rule.Level == "Advisory" {
				continue
			}
		case "deviation":
			if rule.Level == "Required" && rule.Deviations == "approval-required" {
				continue
			}
		case "inapplicable":
			if !slices.Contains(fixedDecisions(), rule.ID) {
				continue
			}
		}
		return fmt.Errorf("unresolved configuration decision %s", rule.ID)
	}
	return nil
}

// Check the shape of the authenticated native report as well as the
// independently supplied fingerprint. A shortened context cannot pass.
func completeContext(data object) bool {
	keys := []string{"revision", "subject", "standard", "target", "policy", "manifest", "go", "modules", "tags", "cgo", "tools", "inputs"}
	if _, err := fields(data, keys, nil); err != nil || !validHash(text(data["manifest"])) || text(data["go"]) == "" {
		return false
	}
	if _, ok := data["tags"].(string); !ok || !slices.Contains([]string{"0", "1"}, text(data["cgo"])) {
		return false
	}
	for _, name := range []string{"modules", "tools", "inputs"} {
		items, ok := data[name].(object)
		if !ok || len(items) == 0 {
			return false
		}
		for k, v := range items {
			if text(k) == "" || text(v) == "" || name != "modules" && !validHash(text(v)) {
				return false
			}
		}
	}
	return true
}
