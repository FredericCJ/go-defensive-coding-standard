// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package diagnostics

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// The pinned golangci-lint SARIF exporter emits a point even when JSON also
// supplies a LineRange. Compare every shared coordinate, keeping both raw
// documents. The exporter writes literal paths in uri, including '%' bytes.
type identity struct {
	rule, message, file string
	line, column        int64
}

func readReport(dir, prefix, suffix string, dst *map[string]any) error {
	data, err := checkio.Read(filepath.Join(dir, "lint"+suffix))
	if err != nil {
		return err
	}
	if prefix != "" {
		file, openErr := os.OpenFile(filepath.Clean(prefix+".raw"+suffix), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if openErr != nil {
			return openErr
		}
		_, err = file.Write(data)
		if err = errors.Join(err, file.Close()); err != nil {
			return err
		}
	}
	return checkio.Decode(data, dst)
}

func point(rule, message string, path, line, column any) (identity, error) {
	filename, ok := path.(string)
	n, validLine := line.(json.Number)
	c, validColumn := column.(json.Number)
	if !ok || !filepath.IsLocal(filename) || rule == "" || message == "" || !validLine || !validColumn {
		return identity{}, errors.New("invalid diagnostic identity")
	}
	row, err := n.Int64()
	col, colErr := c.Int64()
	if err != nil || colErr != nil || row < 1 || col < 1 {
		return identity{}, errors.New("invalid diagnostic coordinates")
	}
	return identity{rule, message, filepath.Clean(filename), row, col}, nil
}

func issueKey(issue map[string]any, rule, message string) (identity, error) {
	pos, ok := issue["Pos"].(map[string]any)
	if !ok {
		return identity{}, errors.New("missing diagnostic position")
	}
	return point(rule, message, pos["Filename"], pos["Line"], pos["Column"])
}

func resultKey(result map[string]any, rule, message string) (identity, error) {
	locations, ok := result["locations"].([]any)
	if !ok || len(locations) != 1 {
		return identity{}, errors.New("expected one SARIF location")
	}
	loc, ok := locations[0].(map[string]any)
	physical, hasPhysical := loc["physicalLocation"].(map[string]any)
	artifact, hasArtifact := physical["artifactLocation"].(map[string]any)
	region, hasRegion := physical["region"].(map[string]any)
	if !ok || !hasPhysical || !hasArtifact || !hasRegion || len(region) != 2 {
		return identity{}, errors.New("expected a SARIF point location")
	}
	return point(rule, message, artifact["uri"], region["startLine"], region["startColumn"])
}
