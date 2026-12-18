// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package classroom checks the matched student and reference exercises.
package classroom

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type exercise struct {
	name    string
	passing []string
	failing map[string]string
}

func TestExercises(t *testing.T) {
	cases := []exercise{
		{"grades", []string{"TestValidBatch"}, map[string]string{
			"TestRollback":        "failed import changed the book",
			"TestExistingZero":    "invalid batch succeeded",
			"TestRepeatedStudent": "invalid batch succeeded",
			"TestRange":           "invalid batch succeeded",
			"TestOversize":        "invalid batch succeeded",
		}},
		{"assignments", []string{"TestSingleSlot", "TestAdmission"}, map[string]string{
			"TestOrder":       "want [2 1 4]",
			"TestPartialSlot": "want [2]",
			"TestCancelled":   "cancellation lost",
		}},
		{"reservations", []string{"TestInsufficient", "TestExactReplay"}, map[string]string{
			"TestLostReply":       "invalid booking or insufficient stock",
			"TestRooms":           "wrong stock",
			"TestChangedQuantity": "conflicting request",
		}},
		{"files", []string{"TestExactBoundary", "TestReadFailure"}, map[string]string{
			"TestFragmented": "unexpected EOF",
			"TestFinalBytes": "got 0 pages, EOF",
			"TestTrailing":   "published 21 pages",
			"TestOversize":   "published 21 pages",
			"TestDuplicate":  "published 2 pages",
			"TestExactName":  "published 8 pages",
			"TestUnknown":    "published 1 pages",
		}},
		{"telemetry", []string{"TestWholeBudget"}, map[string]string{
			"TestBorrow":         "sensor overwrite changed the reading",
			"TestSnapshot":       "caller edited the collector",
			"TestCombinedBudget": "batch crossed the memory budget",
			"TestSpareCapacity":  "next append overwrote bytes",
			"TestReset":          "old tenant bytes survived reset",
		}},
	}
	entries, err := os.ReadDir("testdata")
	if err != nil || len(entries) != len(cases) {
		t.Fatalf("exercise inventory changed: %v", err)
	}
	for _, lesson := range cases {
		t.Run(lesson.name, func(t *testing.T) {
			dir := copyProject(t, lesson.name)
			lesson.run(t, dir, "starter")
			lesson.run(t, dir, "solution")
		})
	}
}

func copyProject(t *testing.T, name string) string {
	t.Helper()
	root, err := os.OpenRoot(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	student, err := root.ReadFile("starter/lab_test.go")
	if err != nil {
		t.Fatal(err)
	}
	reference, err := root.ReadFile("solution/lab_test.go")
	if err != nil || !bytes.Equal(student, reference) {
		t.Fatalf("starter and solution tests differ: %v", err)
	}
	dir := t.TempDir()
	if err = os.CopyFS(dir, root.FS()); err != nil {
		t.Fatal(err)
	}
	return dir
}

type transcript struct {
	bytes.Buffer
}

// Store only bounded diagnostic output from subprocesses.
func (log *transcript) Write(p []byte) (int, error) {
	if len(p) > (1<<20)-log.Len() {
		return 0, errors.New("exercise output exceeded 1 MiB")
	}
	return log.Buffer.Write(p)
}

func (ex exercise) run(t *testing.T, dir, side string) {
	t.Helper()
	ctx, stop := context.WithTimeout(t.Context(), 2*time.Minute)
	defer stop()
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-mod=readonly", "-p", "2", "-count=1", "-timeout=20s")
	if side == "solution" {
		cmd.Args = append(cmd.Args, "-race")
	}
	cmd.Args = append(cmd.Args, "./"+side)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=", "GOENV=off", "GOPROXY=off", "CGO_ENABLED=1")
	cmd.WaitDelay = 2 * time.Second
	var log transcript
	cmd.Stdout = &log
	cmd.Stderr = &log
	err := cmd.Run()
	var exit *exec.ExitError
	if ctx.Err() != nil || side == "starter" && (!errors.As(err, &exit) || exit.ExitCode() != 1) || side == "solution" && err != nil {
		t.Fatalf("%s unexpected exit: %v\n%s", side, err, log.String())
	}
	ex.check(t, side, log.Bytes())
}

func (ex exercise) check(t *testing.T, side string, raw []byte) {
	t.Helper()
	want := map[string]string{"": "pass"}
	for _, name := range ex.passing {
		want[name] = "pass"
	}
	for name := range ex.failing {
		want[name] = "pass"
		if side == "starter" {
			want[name] = "fail"
			want[""] = "fail"
		}
	}
	module := "example.org/gdcs/classroom/" + ex.name + "/" + side
	messages := make(map[string]string)
	got := make(map[string]string)
	for line := range bytes.Lines(raw) {
		var event struct{ Package, Test, Action, Output string }
		if err := json.Unmarshal(line, &event); err != nil || event.Package != module {
			t.Fatalf("%s unexpected package event %s: %v", side, line, err)
		}
		if _, known := want[event.Test]; !known {
			t.Fatalf("unplanned test %q", event.Test)
		}
		switch event.Action {
		case "start", "run": // Terminal events below account for completion.
		case "output":
			if strings.Contains(event.Output, "panic:") || strings.Contains(event.Output, "DATA RACE") || strings.Contains(event.Output, "fatal error:") {
				t.Fatalf("unexpected failure: %s", event.Output)
			}
			messages[event.Test] += event.Output
		case "pass", "fail":
			if _, seen := got[event.Test]; seen {
				t.Fatalf("duplicate test verdict %q", event.Test)
			}
			got[event.Test] = event.Action
		default:
			t.Fatalf("unexpected action %q for %q", event.Action, event.Test)
		}
	}
	if !maps.Equal(want, got) {
		t.Fatalf("%s outcomes %v, expected %v\n%s", side, got, want, raw)
	}
	if side == "starter" {
		for name, detail := range ex.failing {
			if !strings.Contains(messages[name], detail) {
				t.Errorf("%s must report %q, got %q", name, detail, messages[name])
			}
		}
	}
}
