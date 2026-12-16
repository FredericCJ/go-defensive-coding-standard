// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestFuzzCounts(t *testing.T) {
	if got, err := preserveCount("execs: 5\nexecs: 1024 (1000/sec)\n", nil); err != nil || got != 1024 {
		t.Fatalf("final fuzz counter %d: %v", got, err)
	}
	for _, log := range []string{"", "execs: 0", "execs: 18446744073709551616", "execs: -1"} {
		if _, err := preserveCount(log, nil); err == nil {
			t.Errorf("accepted invalid counter %q", log)
		}
	}
	if _, err := preserveCount("execs: 100", context.Canceled); !errors.Is(err, context.Canceled) {
		t.Errorf("child cancellation lost: %v", err)
	}
}

func TestInventory(t *testing.T) {
	r := &run{}
	r.inventory()
	if r.err != nil || r.report.Checks != 11 {
		t.Fatalf("inventory cases %d: %v", r.report.Checks, r.err)
	}
}

func TestWorkspaceFailure(t *testing.T) {
	tmp, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := tmp.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	r := &run{tmp: tmp}
	r.write("sample", "original")
	r.mutate("sample", "missing", "unexpected")
	if r.err == nil {
		t.Fatal("missing edit was accepted")
	}
	r.write("sample", "overwrite")
	r.remove("sample")
	data, err := tmp.ReadFile("sample")
	if err != nil || string(data) != "original" {
		t.Fatalf("mutation after error: %q %v", data, err)
	}
	r.conformity(t.Context())
	if r.report.Checks != 0 {
		t.Fatal("success after failure")
	}
}

func TestInvocationGuard(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		args []string
	}{
		{".", nil}, {"..", []string{"git", "status"}}, {".", []string{"unknown"}}, {".", []string{"go", "version\n"}},
	} {
		r := &run{}
		r.command(t.Context(), tc.dir, tc.args...)
		if r.err == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
}
