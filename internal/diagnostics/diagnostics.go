// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package diagnostics attaches candidate directive IDs to both reporting formats.
package diagnostics

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

// IDs maps an observed diagnostic to triage candidates. Unrecognized messages
// still block acceptance and need a recorded decision under GOV-05.
func IDs(tool, message string) []string {
	if tool == "forbidigo" {
		switch {
		case strings.Contains(message, "`panic`") || strings.Contains(message, "`recover`"):
			return []string{"CTL-05"}
		case strings.Contains(message, "`print`") || strings.Contains(message, "`println`"):
			return []string{"CTL-06"}
		}
	}
	if tool == "govet" && strings.HasPrefix(message, "nilness: nil dereference in map update") {
		return []string{"DAT-04"}
	}
	if tool == "errcheck" && message == "Error return value is not checked" {
		return []string{"ERR-01", "ERR-02"}
	}
	code, _, _ := strings.Cut(message, ":")
	if id, ok := codes[tool][code]; ok {
		return []string{id}
	}
	if id, ok := defaults[tool]; ok {
		return []string{id}
	}
	return []string{"GOV-05"}
}

// Enrich reads a pair of linter outputs from an isolated scratch directory.
// It writes annotated copies only when a reporting prefix was requested.
func Enrich(dir, prefix string) ([]string, error) {
	var doc, sarif map[string]any
	if err := checkio.Load(filepath.Join(dir, "lint.json"), &doc); err != nil {
		return nil, err
	}
	if err := checkio.Load(filepath.Join(dir, "lint.sarif"), &sarif); err != nil {
		return nil, err
	}
	raw, ok := doc["Issues"]
	if !ok {
		return nil, errors.New("missing lint issues")
	}
	issues, ok := raw.([]any)
	if raw != nil && !ok {
		return nil, errors.New("invalid lint issues")
	}
	codesFound := map[string]bool{}
	for _, value := range issues {
		row, valid := value.(map[string]any)
		tool, hasTool := row["FromLinter"].(string)
		msg, hasMsg := row["Text"].(string)
		if !valid || !hasTool || !hasMsg {
			return nil, errors.New("invalid diagnostic")
		}
		ids := IDs(tool, msg)
		row["DirectiveIds"] = ids
		for _, id := range ids {
			codesFound[id] = true
		}
	}
	runs, ok := sarif["runs"].([]any)
	if !ok || len(runs) == 0 {
		return nil, errors.New("missing SARIF runs")
	}
	count := 0
	for _, v := range runs {
		run, ok := v.(map[string]any)
		results, hasResults := run["results"].([]any)
		if !ok || !hasResults {
			return nil, errors.New("invalid SARIF run")
		}
		for _, res := range results {
			if err := annotate(res); err != nil {
				return nil, err
			}
			count++
		}
	}
	if count != len(issues) {
		return nil, fmt.Errorf("inconsistent JSON and SARIF counts %d and %d", len(issues), count)
	}
	if prefix != "" {
		if err := checkio.Save(prefix+".json", doc); err != nil {
			return nil, err
		}
		if err := checkio.Save(prefix+".sarif", sarif); err != nil {
			return nil, err
		}
	}
	return slices.Sorted(maps.Keys(codesFound)), nil
}

func annotate(result any) error {
	entry, ok := result.(map[string]any)
	tool, hasTool := entry["ruleId"].(string)
	msg, hasMsg := entry["message"].(map[string]any)
	text, hasText := msg["text"].(string)
	if !ok || !hasTool || !hasMsg || !hasText {
		return errors.New("invalid SARIF result")
	}
	props, valid := entry["properties"].(map[string]any)
	if !valid {
		if _, exists := entry["properties"]; exists {
			return errors.New("invalid SARIF properties")
		}
		props = map[string]any{}
		entry["properties"] = props
	}
	props["directiveIds"] = IDs(tool, text)
	return nil
}

var defaults = map[string]string{
	"asasalint": "DAT-02", "bidichk": "SEC-06", "bodyclose": "NET-03",
	"contextcheck": "CTX-02", "depguard": "SYS-01", "durationcheck": "NUM-06",
	"errcheck": "ERR-01", "errorlint": "ERR-04", "exhaustive": "CTL-03",
	"gocheckcompilerdirectives": "DOC-04", "gochecknoinits": "API-03",
	"ineffassign": "CTL-01", "iotamixing": "CTL-03", "makezero": "DAT-02",
	"nilerr": "ERR-03", "nilnesserr": "ERR-03", "nolintlint": "GOV-03",
	"predeclared": "NAM-03", "rowserrcheck": "RES-05", "sqlclosecheck": "RES-05",
	"unused": "CTL-01",
}
var codes = map[string]map[string]string{
	"gosec": {"G101": "SEC-02", "G115": "NUM-02", "G116": "SEC-06",
		"G402": "NET-02", "G704": "NET-04"},
	"gocritic": {"offBy1": "DAT-06", "badLock": "CON-02", "appendAssign": "DAT-02",
		"exitAfterDefer": "CTL-06", "badSyncOnceFunc": "CON-02"},
	"govet": {"copylocks": "CON-02", "waitgroup": "CON-03", "shadow": "NAM-03",
		"lostcancel": "CTX-03", "unsafeptr": "SYS-02", "cgocall": "SYS-02",
		"shift": "NUM-04", "errorsas": "ERR-04", "slog": "SEC-05"},
	"revive": {"exported": "DOC-01", "package-comments": "DOC-01", "defer": "RES-02",
		"receiver-naming": "NAM-04", "var-naming": "NAM-01",
		"error-naming": "NAM-05", "error-strings": "NAM-05",
		"context-as-argument": "CTX-01", "context-keys-type": "CTX-04",
		"dot-imports": "IMP-04", "blank-imports": "IMP-04",
		"import-shadowing": "NAM-03", "deep-exit": "CTL-06",
		"waitgroup-by-value": "CON-02", "error-return": "ERR-03"},
	"staticcheck": {"SA5000": "DAT-04", "SA5001": "RES-01", "SA2000": "CON-03",
		"SA9009": "DOC-04"},
}
