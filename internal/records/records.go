// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package records checks the syntax of the handbook's data and configuration examples.
package records

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/contract"
	"github.com/editorconfig/editorconfig-core-go/v2"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/mod/modfile"
)

// Check parses structured excerpts. The Go build and the two-sided behavioral
// comparisons run in the isolated illustration battery. Shell syntax is checked
// without executing the commands. Text and diff are presentation formats.
func Check(ctx context.Context, language, code string) error {
	if len(code) > 1<<20 || strings.TrimSpace(code) == "" || !utf8.ValidString(code) || strings.ContainsRune(code, 0) {
		return errors.New("invalid excerpt length or encoding")
	}
	data := []byte(code)
	switch language {
	case "go", "diff", "text":
		return nil
	case "json":
		var v any
		return contract.Decode(data, &v)
	case "yaml":
		var v map[string]any
		if err := contract.YAML(data, &v); err != nil {
			return err
		}
		if v == nil {
			return errors.New("expected YAML record")
		}
		return nil
	case "toml":
		var v map[string]any
		return toml.Unmarshal(data, &v)
	case "ini":
		// Every INI example in the handbook is an EditorConfig section.
		config, err := editorconfig.Parse(strings.NewReader(code))
		if err != nil {
			return err
		}
		if len(config.Definitions) == 0 {
			return errors.New("missing EditorConfig section")
		}
		return nil
	case "gomod":
		_, err := modfile.Parse("sample.mod", data, nil)
		return err
	case "sh":
		timeout, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		command := exec.CommandContext(timeout, "sh", "-n")
		command.Env = []string{"LC_ALL=C"}
		command.Stdin = strings.NewReader(code)
		return command.Run()
	default:
		return fmt.Errorf("unsupported excerpt language %q", language)
	}
}
