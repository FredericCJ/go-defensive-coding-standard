// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestB28FileViews(t *testing.T) {
	dir := t.TempDir()
	path, alias := filepath.Join(dir, "owned"), filepath.Join(dir, "alias")
	// Only the fixture controls this directory. Never truncate on a collision.
	w, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.WriteString("old"); err != nil {
		t.Fatal(err)
	}
	if err = os.Link(path, alias); err != nil {
		t.Fatal(err)
	}
	if _, err = os.OpenFile(alias, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); !errors.Is(err, os.ErrExist) {
		t.Fatal("RES-07 alias collision", err)
	}
	r, err := os.Open(alias)
	if err != nil {
		t.Fatal(err)
	}
	rd, err := r.Stat()
	if err != nil {
		t.Fatal(err)
	}
	wr, err := w.Stat()
	if err != nil || !rd.Mode().IsRegular() || !os.SameFile(rd, wr) {
		t.Fatal("RES-07 identity", err)
	}
	if _, err = r.WriteString("x"); err == nil {
		t.Fatal("RES-07 wrong mode")
	}
	view := bufio.NewReader(r)
	if old, err := view.Peek(3); err != nil || string(old) != "old" {
		t.Fatal("RES-07 unexpected truncation", err)
	}

	if _, err = w.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	b := bufio.NewWriter(w)
	if _, err = b.WriteString("new"); err != nil {
		t.Fatal(err)
	}
	if old, err := os.ReadFile(alias); err != nil || string(old) != "old" {
		t.Fatal("invalid pending view", err)
	}
	if err = b.Flush(); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if stale, err := view.Peek(3); err != nil || string(stale) != "old" {
		t.Fatal("invalid cached view", err)
	}
	if err = r.Close(); err != nil {
		t.Fatal(err)
	}
	if fresh, err := os.ReadFile(alias); err != nil || string(fresh) != "new" {
		t.Fatal("RES-08 unpublished bytes", err)
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

func TestB28UnsupportedViews(t *testing.T) {
	rd, wr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	info, err := rd.Stat()
	if err != nil || info.Mode().IsRegular() {
		t.Fatal("RES-07 pipe misclassified", err)
	}
	if err = rd.Close(); err != nil {
		t.Fatal(err)
	}
	if err = wr.Close(); err != nil {
		t.Fatal(err)
	}
	b := bufio.NewWriter(shortWriter{})
	if _, err = b.WriteString("pending"); err != nil {
		t.Fatal(err)
	}
	if err = b.Flush(); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal("RES-08 ignored flush failure", err)
	}
}
