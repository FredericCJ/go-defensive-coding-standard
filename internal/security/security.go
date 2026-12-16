// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package security validates the external control register independently of
// the GDCS conformity decision. It evaluates self-reports, never certification.
package security

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

type object = map[string]any

// Each pin covers the exact edition, profile and sorted ID=level pairs.
var targets = map[string]struct{ version, profile, digest string }{
	"ASVS": {"5.0.0", "service", "3e51ab9bcc90476d80a731eb6abbfb47937f7446e0dae0af2763061d99f866a7"},
	"OSPS": {"2026.08.28", "open-source", "5dc4fa0dfab7d4ac6e9d577697f8c331cd908a19f6b4b7c4d520afc273ed0fd5"},
	"SLSA": {"1.2", "distribution", "7c7c0de4febacde49efdff035c5bf0691272e90773ff48c76ea2a3dc8bde7709"},
}

func str(v any) string {
	s, ok := v.(string)
	if !ok || s != strings.TrimSpace(s) || strings.ContainsAny(s, "\n\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029") {
		return ""
	}
	return s
}

func labels(v any, pattern *regexp.Regexp) ([]string, error) {
	raw, ok := v.([]any)
	if !ok {
		return nil, errors.New("expected labels")
	}
	seen := make(map[string]bool)
	data := make([]string, 0, len(raw))
	for _, value := range raw {
		s := str(value)
		if !pattern.MatchString(s) || seen[s] {
			return nil, fmt.Errorf("invalid label %q", s)
		}
		seen[s] = true
		data = append(data, s)
	}
	return data, nil
}

var directiveID = regexp.MustCompile(`^[A-Z]{3}-[0-9]{2,}$`)
var riskID = regexp.MustCompile(`^(?:A(?:0[1-9]|10):2025|API(?:[1-9]|10):2023)$`)

type register struct {
	rows              []object
	risks, frameworks object
	digest            string
}

func load(path string) (register, error) {
	var reg register
	if path == "" {
		path = filepath.Join(checkio.Home(), "standard/controls.json")
	}
	data, err := checkio.Read(path)
	if err != nil {
		return reg, err
	}
	reg.digest = checkio.Sum(data)
	var doc object
	if err = checkio.Decode(data, &doc); err != nil {
		return reg, err
	}
	frameworks, ok := doc["frameworks"].(object)
	if !ok || len(frameworks) != len(targets) {
		return reg, errors.New("unexpected security framework set")
	}
	risks, ok := doc["risks"].(object)
	if !ok {
		return reg, errors.New("missing risk families")
	}
	reg.frameworks, reg.risks = frameworks, risks
	for key, version := range map[string]string{"A": "2025", "API": "2023"} {
		source, valid := risks[key].(object)
		if !valid || source["version"] != version {
			return reg, errors.New("unexpected risk reference edition")
		}
	}
	rows, ok := doc["controls"].([]any)
	if !ok {
		return reg, errors.New("missing controls")
	}
	seen := make(map[string]bool)
	inventory := make(map[string][]string)
	for _, raw := range rows {
		row, valid := raw.(object)
		if !valid {
			return reg, errors.New("invalid control")
		}
		id, framework := str(row["id"]), str(row["framework"])
		if seen[id] {
			return reg, fmt.Errorf("duplicate control %s", id)
		}
		seen[id] = true
		if err = validate(row, framework); err != nil {
			return reg, fmt.Errorf("control %s: %w", id, err)
		}
		level, number := row["level"].(json.Number)
		if !number {
			return reg, errors.New("expected numeric level")
		}
		if _, err = level.Int64(); err != nil {
			return reg, err
		}
		inventory[framework] = append(inventory[framework], id+"="+level.String())
		reg.rows = append(reg.rows, row)
	}
	for name, target := range targets {
		source, valid := frameworks[name].(object)
		slices.Sort(inventory[name])
		digest := checkio.Sum([]byte(strings.Join(inventory[name], "\n")))
		if !valid || source["version"] != target.version || source["profile"] != target.profile || str(source["source"]) == "" || digest != target.digest {
			return reg, fmt.Errorf("unexpected %s edition or control population", name)
		}
	}
	return reg, nil
}

func validate(row object, framework string) error {
	for _, key := range []string{"id", "framework", "profile", "owner", "rationale", "evidence_needed", "evidence_class", "relation"} {
		if str(row[key]) == "" {
			return fmt.Errorf("missing control field %s", key)
		}
	}
	target, ok := targets[framework]
	if !ok || row["profile"] != target.profile || framework != "ASVS" && str(row["anchor"]) == "" {
		return errors.New("unexpected profile or anchor")
	}
	refs, err := labels(row["directives"], directiveID)
	if err != nil {
		return err
	}
	relation := "external"
	if len(refs) > 0 {
		relation = "supports"
	}
	risks, err := labels(row["risks"], riskID)
	if err != nil || len(risks) == 0 || row["relation"] != relation {
		return errors.New("invalid relationship or risks")
	}
	return nil
}

func support() (map[string][]string, error) {
	raw, err := checkio.Read(filepath.Join(checkio.Home(), "docs/directives.json"))
	if err != nil {
		return nil, err
	}
	var doc struct {
		Directives []struct {
			ID       string
			Profiles []string
		}
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	ids := make(map[string][]string)
	for _, d := range doc.Directives {
		ids[d.ID] = d.Profiles
	}
	return ids, nil
}

// Report checks an optional decision object against the scoped controls. An
// empty controls path selects the trusted installation's control register.
func Report(profiles []string, evidence map[string]any, controls string, subject map[string]any) (map[string]any, error) {
	active := append([]string{"baseline"}, profiles...)
	slices.Sort(active)
	active = slices.Compact(active)
	for _, p := range active {
		if !slices.Contains([]string{"baseline", "service", "memory-sensitive", "external-memory", "open-source", "distribution"}, p) {
			return nil, fmt.Errorf("unknown profile %q", p)
		}
	}
	reg, err := load(controls)
	if err != nil {
		return nil, err
	}
	directives, err := support()
	if err != nil {
		return nil, err
	}
	selected := object{}
	counts := map[string]int{"verified": 0, "inapplicable": 0, "partial": 0, "failed": 0, "missing": 0}
	verified := make(map[string]bool)
	rows := make([]any, 0, len(reg.rows))
	for _, row := range reg.rows {
		if !slices.Contains(active, str(row["profile"])) {
			continue
		}
		key := str(row["id"])
		framework := str(row["framework"])
		selected[framework] = reg.frameworks[framework]
		links, linkErr := labels(row["directives"], directiveID)
		if linkErr != nil {
			return nil, linkErr
		}
		outside := make([]string, 0)
		for _, id := range links {
			roles, ok := directives[id]
			if !ok {
				return nil, fmt.Errorf("unknown support link %q", id)
			}
			if !slices.ContainsFunc(roles, func(role string) bool { return slices.Contains(active, role) }) {
				outside = append(outside, id)
			}
		}
		row["outsideProfiles"] = outside
		status := "missing"
		if value, exists := evidence[key]; exists {
			decision, valid := value.(object)
			status = str(decision["status"])
			if !valid || len(decision) != 3 || !slices.Contains([]string{"verified", "inapplicable", "partial", "failed"}, status) || str(decision["evidence"]) == "" || str(decision["rationale"]) == "" {
				return nil, fmt.Errorf("invalid evidence for %s", key)
			}
			row["evidence"], row["assessment_rationale"] = decision["evidence"], decision["rationale"]
			if status == "verified" {
				verified[framework] = true
			}
		}
		row["status"] = status
		counts[status]++
		rows = append(rows, row)
	}
	if len(evidence) != len(rows)-counts["missing"] {
		return nil, errors.New("unknown or out-of-scope evidence IDs")
	}
	status := "reported"
	if len(selected) == 0 || len(verified) != len(selected) || counts["missing"] > 0 || counts["partial"] > 0 {
		status = "incomplete"
	}
	if counts["failed"] > 0 {
		status = "findings"
	}
	return object{"status": status, "basis": "reported evidence only", "context": subject, "register": reg.digest, "profiles": active,
		"frameworks": selected, "risks": reg.risks, "counts": counts, "controls": rows}, nil
}

// Run prints the gap report for gdcs security.
func Run(args []string) error {
	var profiles []string
	fs := flag.NewFlagSet("gdcs security", flag.ContinueOnError)
	path := fs.String("evidence", "", "JSON decisions by control ID")
	fs.Func("profile", "project profile (repeatable)", func(p string) error { profiles = append(profiles, p); return nil })
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	var evidence object
	if *path != "" {
		if err := checkio.Load(*path, &evidence); err != nil {
			return err
		}
		if evidence == nil {
			return errors.New("expected decision object")
		}
	}
	doc, err := Report(profiles, evidence, "", nil)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}
