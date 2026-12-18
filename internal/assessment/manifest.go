// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

type object = map[string]any

// Config is the reviewed scope of a project.
type Config struct {
	Version                                           int
	Filename, Digest                                  string
	Profiles, Targets, Adapters, Tuning, Requirements []string
	Modules, Exclusions                               map[string]string
	Envelopes, Workloads                              map[string]any
}

func fields(value any, required, optional []string) (object, error) {
	row, ok := value.(object)
	if !ok {
		return nil, errors.New("expected an object")
	}
	for _, key := range required {
		if _, ok := row[key]; !ok {
			return nil, fmt.Errorf("missing field %q", key)
		}
	}
	for key := range row {
		if !slices.Contains(required, key) && !slices.Contains(optional, key) {
			return nil, fmt.Errorf("unexpected field %q", key)
		}
	}
	return row, nil
}

func text(v any) string {
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) != s || strings.ContainsAny(s, "\n\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029") {
		return ""
	}
	return s
}

func list(v any) ([]string, error) {
	vals, ok := v.([]any)
	if !ok {
		return nil, errors.New("expected a list")
	}
	found := make(map[string]bool)
	items := make([]string, 0, len(vals))
	for _, val := range vals {
		key := text(val)
		if key == "" || found[key] {
			return nil, errors.New("expected unique single-line strings")
		}
		found[key] = true
		items = append(items, key)
	}
	return items, nil
}

func integer(v any) int64 {
	n, ok := v.(json.Number)
	if !ok {
		return -1
	}
	i, err := n.Int64()
	if err != nil || i < 0 {
		return -1
	}
	return i
}

func number(v any) float64 {
	n, ok := v.(json.Number)
	if !ok {
		return -1
	}
	f, err := n.Float64()
	if err != nil || f < 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return -1
	}
	return f
}

func account(id string) bool {
	return regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._@-]{0,127}$`).MatchString(id)
}

var profiles = []string{"baseline", "open-source", "service", "distribution", "memory-sensitive", "external-memory"}

// Manifest loads the default manifest when present. Only complete native
// assessments require version 5 and a match between roles and workloads.
func Manifest(path string, extra []string, full bool) (Config, error) {
	var cfg Config
	for _, name := range extra {
		if !slices.Contains(profiles, name) {
			return cfg, fmt.Errorf("unknown profile %s", name)
		}
	}
	if path == "" {
		path = ".gdcs.json"
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) && !full {
			cfg.Profiles = append([]string{"baseline"}, extra...)
			slices.Sort(cfg.Profiles)
			cfg.Profiles = slices.Compact(cfg.Profiles)
			return cfg, nil
		}
	}
	raw, err := checkio.Read(path)
	if err != nil {
		return cfg, err
	}
	var doc object
	if err = checkio.Decode(raw, &doc); err != nil {
		return cfg, err
	}
	cfg.Filename = path
	cfg.Digest = checkio.Sum(raw)
	err = parseManifest(&cfg, doc, extra, full)
	return cfg, err
}

func parseManifest(c *Config, doc object, extra []string, full bool) error {
	_, err := fields(doc, []string{"version", "profiles", "modules", "targets", "exclusions"}, []string{"adapters", "tuning", "workloads", "profileReasons", "requirements", "envelopes"})
	if err != nil {
		return err
	}
	version := integer(doc["version"])
	if version != 5 && (full || version != 4 && version != 3) {
		return errors.New("use version 5 for conformity")
	}
	c.Version = int(version)
	c.Profiles, err = list(doc["profiles"])
	if err != nil || !slices.Contains(c.Profiles, "baseline") {
		return errors.New("missing baseline or invalid profiles")
	}
	for _, p := range c.Profiles {
		if !slices.Contains(profiles, p) {
			return fmt.Errorf("unknown profile %q", p)
		}
	}
	for _, p := range extra {
		if !slices.Contains(c.Profiles, p) {
			if full {
				return errors.New("extra profile outside manifest")
			}
			c.Profiles = append(c.Profiles, p)
		}
	}
	slices.Sort(c.Profiles)
	c.Targets, err = list(doc["targets"])
	if err != nil || len(c.Targets) == 0 {
		return errors.New("missing targets")
	}
	for _, target := range c.Targets {
		if !regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+$`).MatchString(target) {
			return errors.New("invalid target")
		}
	}
	modules, ok := doc["modules"].(object)
	if !ok || len(modules) == 0 {
		return errors.New("missing module scope")
	}
	c.Modules = map[string]string{}
	for k, v := range modules {
		if text(k) == "" || !regexp.MustCompile(`^1\.\d+(?:\.\d+)?$`).MatchString(text(v)) {
			return errors.New("invalid module")
		}
		c.Modules[k] = text(v)
	}
	for k, dst := range map[string]*[]string{"adapters": &c.Adapters, "tuning": &c.Tuning} {
		if val, exists := doc[k]; exists {
			*dst, err = list(val)
			if err != nil {
				return err
			}
			for _, pkg := range *dst {
				if strings.Contains(pkg, "...") || !regexp.MustCompile(`^[a-zA-Z0-9_.~+/-]+$`).MatchString(pkg) {
					return errors.New("invalid package path")
				}
			}
		}
	}
	for k, dst := range map[string]*object{"workloads": &c.Workloads, "envelopes": &c.Envelopes} {
		*dst = object{}
		if val, exists := doc[k]; exists {
			*dst, ok = val.(object)
			if !ok {
				return fmt.Errorf("expected %s object", k)
			}
		}
	}
	if err = exclusions(c, doc["exclusions"]); err != nil {
		return err
	}
	if c.Version >= 4 {
		reasons, e := fields(doc["profileReasons"], profiles, nil)
		if e != nil {
			return e
		}
		for _, reason := range reasons {
			if text(reason) == "" {
				return errors.New("missing profile reason")
			}
		}
		c.Requirements, err = list(doc["requirements"])
		if err != nil || len(c.Requirements) == 0 {
			return errors.New("missing product requirements")
		}
	}
	return validateScope(*c, full)
}

type directive struct {
	ID, Level, Deviations string
	Profiles              []string
}

func activeRules(scope []string) ([]directive, error) {
	path := filepath.Join(checkio.Home(), "docs/directives.json")
	raw, err := checkio.Read(path)
	if err != nil {
		return nil, err
	}
	var doc struct{ Directives []directive }
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	active := make([]directive, 0, len(doc.Directives))
	for _, row := range doc.Directives {
		if slices.ContainsFunc(row.Profiles, func(p string) bool { return slices.Contains(scope, p) }) {
			active = append(active, row)
		}
	}
	if len(active) == 0 {
		return nil, errors.New("empty register")
	}
	return active, nil
}

func exclusions(c *Config, v any) error {
	entries, ok := v.(object)
	if !ok {
		return errors.New("invalid exclusions")
	}
	active, err := activeRules(c.Profiles)
	if err != nil {
		return err
	}
	c.Exclusions = map[string]string{}
	for k, reason := range entries {
		if text(reason) == "" || !slices.ContainsFunc(active, func(row directive) bool { return row.ID == k }) {
			return fmt.Errorf("invalid exclusion %q", k)
		}
		c.Exclusions[k] = text(reason)
	}
	return nil
}

var peaks = []string{"peakRSSBytes", "peakCgroupBytes", "peakExternalBytes"}
var metrics = []string{"peakRSSBytes", "peakCgroupBytes", "peakExternalBytes", "p99Ns", "allocsPerOp", "bytesPerOp", "minOpsPerSecond", "liveBytes", "scannableBytes", "gcCPUSeconds", "gcCycles"}

func validateScope(c Config, full bool) error {
	for p, chosen := range map[string]bool{"memory-sensitive": len(c.Workloads) > 0, "external-memory": len(c.Adapters) > 0} {
		if (chosen || full) && chosen != slices.Contains(c.Profiles, p) {
			return fmt.Errorf("manifest mismatch for %s", p)
		}
	}
	if c.Version >= 4 {
		if _, err := fields(c.Envelopes, c.Adapters, nil); err != nil {
			return err
		}
		for _, raw := range c.Envelopes {
			row, err := fields(raw, []string{"quotaBytes", "peakRSSBytes", "peakCgroupBytes"}, nil)
			if err != nil {
				return err
			}
			for _, value := range row {
				if integer(value) < 1 {
					return errors.New("invalid quota")
				}
			}
		}
	}
	for name, value := range c.Workloads {
		spec, err := fields(value, []string{"runner", "load", "limits"}, []string{"median", "minSamples", "trials", "schedule", "launches"})
		if err != nil || text(name) == "" || text(spec["runner"]) == "" || text(spec["load"]) == "" {
			return fmt.Errorf("invalid workload %q", name)
		}
		limits, err := fields(spec["limits"], []string{"peakRSSBytes", "peakCgroupBytes", "p99Ns", "minOpsPerSecond"}, metrics)
		if err != nil {
			return err
		}
		for key, limit := range limits {
			if number(limit) < 0 {
				return fmt.Errorf("invalid limit for %s", key)
			}
		}
		if c.Version < 4 {
			continue
		}
		if !account(text(spec["runner"])) || integer(spec["minSamples"]) < 100 || integer(spec["trials"]) < 10 || number(limits["minOpsPerSecond"]) <= 0 {
			return errors.New("invalid runner, sample, trial count or throughput")
		}
		if c.Version == 5 {
			if _, err = protocol(spec); err != nil {
				return fmt.Errorf("workload %q: %w", name, err)
			}
		}
		median, err := list(spec["median"])
		if err != nil {
			return err
		}
		for _, key := range median {
			if _, ok := limits[key]; !ok || slices.Contains(peaks, key) {
				return errors.New("unknown statistical metric or soft peak limit")
			}
		}
		if len(c.Envelopes) > 0 && limits["peakExternalBytes"] == nil {
			return errors.New("missing external limit")
		}
	}
	return nil
}
