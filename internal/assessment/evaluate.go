// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/security"
)

// Evaluate validates the packet, signed reviews, trace and measured limits.
// Its reports distinguish incomplete evidence from a demonstrated violation.
func Evaluate(ctx context.Context, cfg Config, subject map[string]any, folder, out string, trust Trust, expected string) ([]string, error) {
	if cfg.Version != 4 {
		return nil, errors.New("expected a version 4 manifest")
	}
	data, err := contained(folder, "evidence.json")
	if err != nil {
		return nil, err
	}
	if checkio.Sum(data) != expected {
		return nil, errors.New("changed evidence packet")
	}
	var packet object
	if err = checkio.Decode(data, &packet); err != nil {
		return nil, err
	}
	if _, err = fields(packet, []string{"version", "context", "records", "workloads", "ledger", "trace"}, []string{"controls"}); err != nil {
		return nil, err
	}
	if integer(packet["version"]) != 4 || !sameContext(subject, packet["context"]) {
		return nil, errors.New("evidence context differs from run")
	}
	active, err := activeRules(cfg.Profiles)
	if err != nil {
		return nil, err
	}
	records, ok := packet["records"].(object)
	if !ok {
		return nil, errors.New("missing review records")
	}
	for code := range records {
		if !slices.ContainsFunc(active, func(d directive) bool { return d.ID == code }) {
			return nil, fmt.Errorf("evidence outside scope for %q", code)
		}
	}
	var controls object
	if item, exists := packet["controls"]; exists {
		controls, ok = item.(object)
		if !ok {
			return nil, errors.New("invalid controls")
		}
	}
	gaps, err := security.Report(cfg.Profiles, controls, "", subject)
	if err != nil {
		return nil, err
	}
	if err = checkio.Save(filepath.Join(out, "security-gaps.json"), gaps); err != nil {
		return nil, err
	}
	r := review{folder: folder, subject: subject, trust: trust, cfg: cfg}
	decisions := make(map[string]string)
	verified := make(map[string]bool)
	missing := make([]string, 0)
	failed := make(map[string]bool)
	for _, rule := range active {
		value, found := records[rule.ID]
		if !found {
			if rule.Level == "Advisory" {
				decisions[rule.ID] = "advisory"
			} else {
				decisions[rule.ID] = "missing"
				missing = append(missing, rule.ID)
			}
			continue
		}
		status, reviewErr := r.decision(ctx, rule, value, data, verified)
		if reviewErr != nil {
			return nil, fmt.Errorf("%s: %w", rule.ID, reviewErr)
		}
		decisions[rule.ID] = status
		if status == "failed" && rule.Level != "Advisory" {
			failed[rule.ID] = true
		}
	}
	workloads, err := r.workloads(ctx, packet, failed)
	if err != nil {
		return nil, err
	}
	report := object{"context": subject, "packet": expected, "decisions": decisions, "workloads": workloads, "missing": missing}
	reverse, err := trace(cfg, packet["trace"], records)
	if err != nil {
		if len(failed) == 0 {
			return nil, err
		}
		report["traceError"] = err.Error()
	} else {
		report["reverseTrace"] = reverse
	}
	ids := slices.Sorted(maps.Keys(failed))
	if ids == nil {
		ids = []string{}
	}
	report["findings"] = ids
	switch {
	case len(ids) > 0:
		report["status"] = "findings"
	case len(missing) > 0:
		report["status"] = "incomplete"
	default:
		report["status"] = "passed"
	}
	if err = checkio.Save(filepath.Join(out, "conformity.json"), report); err != nil {
		return nil, err
	}
	if err = saveCSV(out, active, decisions); err != nil {
		return nil, err
	}
	if len(ids) == 0 && len(missing) > 0 {
		return nil, fmt.Errorf("incomplete: Missing evidence for %d directives", len(missing))
	}
	return ids, nil
}

func (r review) workloads(ctx context.Context, packet object, failed map[string]bool) (object, error) {
	rows, ok := packet["ledger"].(object)
	if !ok {
		return nil, errors.New("missing ledger")
	}
	ids, err := Ledger(r.cfg.Envelopes, rows)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		failed[id] = true
	}
	inputs, err := fields(packet["workloads"], slices.Sorted(maps.Keys(r.cfg.Workloads)), nil)
	if err != nil {
		return nil, err
	}
	workloads := object{}
	for _, key := range slices.Sorted(maps.Keys(inputs)) {
		measured, budgetErr := r.budget(ctx, key, inputs[key])
		if budgetErr != nil {
			return nil, fmt.Errorf("workload %s: %w", key, budgetErr)
		}
		workloads[key] = measured
		for _, id := range measured.Findings {
			failed[id] = true
		}
	}
	return workloads, nil
}

func (r review) decision(ctx context.Context, d directive, value any, data []byte, verified map[string]bool) (string, error) {
	row, err := fields(value, []string{"decision", "reviewer", "owner", "date", "expires", "file", "sha256", "reason"}, []string{"deviation"})
	if err != nil {
		return "", err
	}
	status := text(row["decision"])
	if !slices.Contains([]string{"verified", "inapplicable", "deviation", "failed"}, status) {
		return "", errors.New("invalid decision")
	}
	reviewer, owner := text(row["reviewer"]), text(row["owner"])
	if !account(reviewer) || !account(owner) || strings.EqualFold(reviewer, owner) || !slices.Contains(r.trust.Owners, owner) {
		return "", errors.New("unknown owner or self-review")
	}
	if !verified[reviewer] {
		if err = verify(ctx, r.folder, "approval-"+reviewer+".sig", data, reviewer, r.trust.Reviewers, "gdcs-review"); err != nil {
			return "", err
		}
		verified[reviewer] = true
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	start, startErr := time.Parse(time.DateOnly, text(row["date"]))
	end, endErr := time.Parse(time.DateOnly, text(row["expires"]))
	if startErr != nil || endErr != nil || start.After(today) || !end.After(today) {
		return "", errors.New("stale or future review")
	}
	reason := text(row["reason"])
	if reason == "" {
		return "", errors.New("missing rationale")
	}
	if _, err = artifact(r.folder, row); err != nil {
		return "", err
	}
	if excluded, ok := r.cfg.Exclusions[d.ID]; ok || status == "inapplicable" {
		fixed := []string{"GOV-01", "GOV-02", "GOV-04", "GOV-05", "GOV-09", "TST-01", "DEP-01", "MEM-09", "MEM-10", "MEM-11", "MEM-12", "MEM-13"}
		if status != "inapplicable" || excluded != reason || slices.Contains(fixed, d.ID) {
			return "", errors.New("invalid applicability decision")
		}
	}
	if status == "deviation" {
		if d.Deviations != "approval-required" {
			return "", errors.New("waiver prohibited")
		}
		dev, fieldErr := fields(row["deviation"], []string{"id", "risk", "scope", "alternatives", "compensation"}, nil)
		if fieldErr != nil || !regexp.MustCompile(`^DEV-[0-9]+$`).MatchString(text(dev["id"])) {
			return "", errors.New("invalid deviation")
		}
		for _, v := range dev {
			if text(v) == "" {
				return "", errors.New("missing deviation detail")
			}
		}
	} else if _, ok := row["deviation"]; ok {
		return "", errors.New("unexpected deviation")
	}
	return status, nil
}

func trace(cfg Config, value any, records object) (map[string]map[string][]string, error) {
	rows, err := fields(value, cfg.Requirements, nil)
	if err != nil {
		return nil, err
	}
	reverse := make(map[string]map[string][]string)
	for _, key := range cfg.Requirements {
		links, ok := rows[key].([]any)
		if !ok || len(links) == 0 {
			return nil, fmt.Errorf("untraced requirement %s", key)
		}
		for _, v := range links {
			link, fieldErr := fields(v, []string{"module", "symbol", "verification", "owner", "evidence"}, nil)
			if fieldErr != nil {
				return nil, fieldErr
			}
			module, symbol, owner := text(link["module"]), text(link["symbol"]), text(link["owner"])
			if cfg.Modules[module] == "" || symbol == "" || text(link["verification"]) == "" || !account(owner) {
				return nil, errors.New("invalid trace target")
			}
			record, exists := records[text(link["evidence"])].(object)
			if !exists || text(record["owner"]) != owner || !slices.Contains([]string{"verified", "deviation"}, text(record["decision"])) {
				return nil, errors.New("missing trace evidence")
			}
			if reverse[module] == nil {
				reverse[module] = make(map[string][]string)
			}
			reverse[module][symbol] = append(reverse[module][symbol], key)
		}
	}
	if len(reverse) != len(cfg.Modules) {
		return nil, errors.New("untraced module")
	}
	return reverse, nil
}

func saveCSV(out string, active []directive, decisions map[string]string) (result error) {
	f, err := os.OpenFile(filepath.Clean(filepath.Join(out, "decisions.csv")), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, f.Close()) }()
	w := csv.NewWriter(f)
	w.UseCRLF = true
	if err = w.Write([]string{"directive", "decision"}); err != nil {
		return err
	}
	for _, d := range active {
		if err = w.Write([]string{d.ID, decisions[d.ID]}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
