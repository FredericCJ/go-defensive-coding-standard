// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package benchmark

import (
	"os"
	"testing"
)

func TestNormalized(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	save := func(name, content string) {
		t.Helper()
		if writeErr := root.WriteFile(name, []byte(content), 0o600); writeErr != nil {
			t.Fatal(writeErr)
		}
	}
	for _, bad := range []string{"{}", `{"status":"incomplete","mode":"layout"}`, `{"status":"passed","mode":"native"}`, `{`} {
		save("summary.json", bad)
		if _, e := normalized(dir, "layout"); e == nil {
			t.Errorf("accepted summary %s", bad)
		}
	}
	if _, e := normalized(dir, "native"); e == nil {
		t.Fatal("accepted malformed summary")
	}
	save("summary.json", `{"status":"passed","mode":"native"}`)
	if _, e := normalized(dir, "native"); e == nil {
		t.Fatal("missing native reports accepted")
	}
	save("summary.json", `{"status":"passed","mode":"layout","started":"now"}`)
	first, err := normalized(dir, "layout")
	if err != nil {
		t.Fatal(err)
	}
	save("summary.json", `{"finished":"then","mode":"layout","status":"passed"}`)
	second, err := normalized(dir, "layout")
	if err != nil || first != second {
		t.Fatalf("volatile timestamps changed the digest: %v", err)
	}
	save("summary.json", `{"status":"passed","mode":"layout","modules":[]}`)
	third, err := normalized(dir, "layout")
	if err != nil || first == third {
		t.Fatalf("lost module scope: %v", err)
	}
}

func TestSnapshot(t *testing.T) {
	dir := t.TempDir()
	if _, err := databaseDigest(dir); err == nil {
		t.Fatal("empty snapshot accepted")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	if err = root.Mkdir("index", 0o700); err != nil {
		t.Fatal(err)
	}
	if err = root.WriteFile("index/db.json", []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := databaseDigest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = root.WriteFile("index/db.json", []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	after, err := databaseDigest(dir)
	if err != nil || before == after {
		t.Fatalf("missed a changed snapshot %v", err)
	}
	if err = root.Symlink("db.json", "index/alias.json"); err != nil {
		t.Fatal(err)
	}
	if _, err = databaseDigest(dir); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestWorkerScope(t *testing.T) {
	for _, bad := range []string{"", "v3.1.0/alloc-native", "kit/other", "other/native"} {
		if err := worker(t.Context(), bad); err == nil {
			t.Errorf("accepted task %q", bad)
		}
	}
	if err := verify(reference, installation{}); err == nil {
		t.Fatal("missing reference tools accepted")
	}
}
