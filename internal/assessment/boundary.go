// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package assessment validates typed boundaries and signed project evidence.
package assessment

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

// Boundary executes the typed analyzer for one target. Tags are individual
// go flags. An empty prefix disables writing the two diagnostic reports.
func Boundary(ctx context.Context, module string, adapters, tuning, tags []string, prefix string) ([]string, error) {
	flags := strings.Join(append([]string{"-mod=readonly"}, tags...), " ")
	r := checkio.Runner{Dir: module, Extra: []string{"GOFLAGS=" + flags}}
	output, err := r.Output(ctx, "gdcscheck", "-json", "-adapters="+strings.Join(adapters, ","), "-tuning="+strings.Join(tuning, ","), "./...")
	if err != nil {
		return nil, err
	}
	var report map[string]map[string][]map[string]any
	if err = checkio.Decode([]byte(output), &report); err != nil {
		return nil, err
	}
	if report == nil {
		return nil, errors.New("missing boundary report")
	}
	ids := make(map[string]bool)
	results := make([]any, 0)
	for _, pkg := range slices.Sorted(maps.Keys(report)) {
		for name, entries := range report[pkg] {
			if name != "gdcsboundary" || entries == nil {
				return nil, errors.New("boundary analysis incomplete")
			}
			for _, entry := range entries {
				pos, ok := entry["posn"].(string)
				msg, has := entry["message"].(string)
				id, _, _ := strings.Cut(msg, " ")
				if !ok || !has || !slices.Contains([]string{"MEM-11", "MEM-14", "API-07", "NUM-07"}, id) {
					return nil, errors.New("unexpected analyzer diagnostic")
				}
				loc, locErr := location(pos)
				if locErr != nil {
					return nil, locErr
				}
				results = append(results, map[string]any{"ruleId": id, "message": map[string]string{"text": msg}, "locations": []any{loc}})
				if _, err = fmt.Fprintln(os.Stderr, pkg, pos, msg); err != nil {
					return nil, err
				}
				ids[id] = true
			}
		}
	}
	if prefix != "" {
		run := map[string]any{"tool": map[string]any{"driver": map[string]string{"name": "gdcscheck"}}, "results": results}
		if err = checkio.Save(prefix+".json", report); err != nil {
			return nil, err
		}
		if err = checkio.Save(prefix+".sarif", map[string]any{"version": "2.1.0", "runs": []any{run}}); err != nil {
			return nil, err
		}
	}
	return slices.Sorted(maps.Keys(ids)), nil
}

func location(pos string) (map[string]any, error) {
	last := strings.LastIndexByte(pos, ':')
	if last <= 0 {
		return nil, errors.New("missing column")
	}
	prev := strings.LastIndexByte(pos[:last], ':')
	if prev <= 0 || !filepath.IsAbs(pos[:prev]) {
		return nil, errors.New("missing absolute filename or line")
	}
	line, lineErr := strconv.Atoi(pos[prev+1 : last])
	col, colErr := strconv.Atoi(pos[last+1:])
	if lineErr != nil || colErr != nil || line < 1 || col < 1 {
		return nil, errors.New("invalid source position")
	}
	uri := url.URL{Scheme: "file", Path: pos[:prev]}
	return map[string]any{"physicalLocation": map[string]any{
		"artifactLocation": map[string]string{"uri": uri.String()},
		"region":           map[string]int{"startLine": line, "startColumn": col},
	}}, nil
}
