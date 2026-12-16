// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"bufio"
	"errors"
	"io"
	"os"
	"testing"
)

// Close even when Fatal aborts a test. Disarm cleanup before an explicit
// close so a failed close never triggers an unsafe retry.
func closeFile(t *testing.T, f io.Closer) func() {
	t.Helper()
	closed := false
	finish := func() {
		t.Helper()
		if !closed {
			closed = true
			if err := f.Close(); err != nil {
				t.Error(err)
			}
		}
	}
	t.Cleanup(finish)
	return finish
}

func TestB28FileViews(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	closeFile(t, root)
	const path, alias = "owned", "alias"
	// Only the fixture controls this directory. Never truncate on a collision.
	w, err := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	endWrite := closeFile(t, w)
	if _, err = w.WriteString("old"); err != nil {
		t.Fatal(err)
	}
	if err = root.Link(path, alias); err != nil {
		t.Fatal(err)
	}
	collision, err := root.OpenFile(alias, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err == nil {
		closeFile(t, collision)
		t.Fatal("RES-07 alias unexpectedly opened")
	}
	if !errors.Is(err, os.ErrExist) {
		t.Fatal("RES-07 alias collision", err)
	}
	r, err := root.Open(alias)
	if err != nil {
		t.Fatal(err)
	}
	endRead := closeFile(t, r)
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
	if old, peekErr := view.Peek(3); peekErr != nil || string(old) != "old" {
		t.Fatal("RES-07 unexpected truncation", peekErr)
	}

	if _, err = w.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	b := bufio.NewWriter(w)
	if _, err = b.WriteString("new"); err != nil {
		t.Fatal(err)
	}
	if old, readErr := root.ReadFile(alias); readErr != nil || string(old) != "old" {
		t.Fatal("invalid pending view", readErr)
	}
	if err = b.Flush(); err != nil {
		t.Fatal(err)
	}
	endWrite()
	if stale, peekErr := view.Peek(3); peekErr != nil || string(stale) != "old" {
		t.Fatal("invalid cached view", peekErr)
	}
	endRead()
	if fresh, readErr := root.ReadFile(alias); readErr != nil || string(fresh) != "new" {
		t.Fatal("RES-08 unpublished bytes", readErr)
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

func TestB28UnsupportedViews(t *testing.T) {
	rd, wr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	closeFile(t, rd)
	closeFile(t, wr)
	info, err := rd.Stat()
	if err != nil || info.Mode().IsRegular() {
		t.Fatal("RES-07 pipe misclassified", err)
	}
	b := bufio.NewWriter(shortWriter{})
	if _, err = b.WriteString("pending"); err != nil {
		t.Fatal(err)
	}
	if err = b.Flush(); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal("RES-08 ignored flush failure", err)
	}
}
