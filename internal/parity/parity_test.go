// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package parity compares the released checker and its Go successor on the same tree.
package parity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// TestCommands is enabled explicitly in the dual-run container. It does not
// recursively launch the checker when it scans its own tests.
func TestCommands(t *testing.T) {
	if os.Getenv("GDCS_COMPARE") != "1" {
		t.Skip("runs in the comparison job")
	}
	t.Setenv("GDCS_HOME", "/src")
	lint, err := os.ReadFile("/src/.golangci.yml")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, source string
		code         int
		args         []string
	}{
		{"clean", "// Package sample contains controls.\npackage sample\n", 0, nil},
		{"profiles", "// Package sample contains controls.\npackage sample\n", 0, []string{"--profile", "service", "--profile", "open-source", "--profile", "distribution"}},
		{"whitespace", "package  sample\n", 1, []string{"--layout"}},
		{"source", "package sample\r\n", 1, nil},
		{"scoping", "package sample\n", 2, []string{"--module", "missing"}},
		{"diagnostic", "// Package sample contains controls.\npackage sample\n\n// Stop is the failing control.\nfunc Stop() { panic(0) }\n", 1, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range map[string]string{"go.mod": "module example.org/sample\n\ngo 1.26.0\n", ".golangci.yml": string(lint), "sample.go": tc.source} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			initCmd := exec.CommandContext(t.Context(), "git", "init", "-q")
			initCmd.Dir = dir
			if err := initCmd.Run(); err != nil {
				t.Fatal(err)
			}
			first := t.TempDir()
			second := t.TempDir()
			for i, out := range []string{first, second} {
				cmd := exec.CommandContext(t.Context(), "gdcs", "check")
				if i == 0 {
					cmd = exec.CommandContext(t.Context(), "python3", "/src/tools/check-go.py")
				}
				cmd.Dir = dir
				cmd.Args = append(cmd.Args, "--report-dir", out)
				cmd.Args = append(cmd.Args, tc.args...)
				result, runErr := measure(t.Context(), cmd)
				code := 0
				var exit *exec.ExitError
				if errors.As(runErr, &exit) {
					code = exit.ExitCode()
				} else if runErr != nil {
					t.Fatal(runErr)
				}
				t.Logf("implementation=%d %s", i, result)
				if code != tc.code {
					t.Fatalf("expected %d, got %d: %s", tc.code, code, result)
				}
			}
			a, b := read(t, first), read(t, second)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("different output: %v vs %v", a, b)
			}
		})
	}
}

func measure(ctx context.Context, cmd *exec.Cmd) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	start := time.Now()
	data, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		return "", err
	}
	return fmt.Sprintf("elapsed=%s cpu=%s output=%s", time.Since(start), cmd.ProcessState.UserTime()+cmd.ProcessState.SystemTime(), data), err
}

func read(t *testing.T, path string) map[string]any {
	t.Helper()
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	files, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	reports := map[string]any{}
	for _, file := range files {
		data, err := root.ReadFile(file.Name())
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err = json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		if file.Name() == "summary.json" {
			delete(doc, "started")
			delete(doc, "finished")
		}
		reports[file.Name()] = doc
	}
	if _, ok := reports["summary.json"]; !ok {
		t.Fatal("missing summary")
	}
	return reports
}
