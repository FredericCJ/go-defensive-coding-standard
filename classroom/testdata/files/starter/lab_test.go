// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package files

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

const valid = `{"pages":21}`

func checkPages(t *testing.T, r io.Reader) {
	t.Helper()
	if n, err := pages(r); err != nil || n != 21 {
		t.Fatalf("got %d pages, %v", n, err)
	}
}
func reject(t *testing.T, frame string) {
	t.Helper()
	if n, err := pages(strings.NewReader(frame)); err == nil || n != 0 {
		t.Fatalf("published %d pages, %v", n, err)
	}
}
func TestExactBoundary(t *testing.T) {
	checkPages(t, strings.NewReader(valid+strings.Repeat(" ", maxBytes-len(valid))))
}
func TestFragmented(t *testing.T) { checkPages(t, iotest.OneByteReader(strings.NewReader(valid))) }
func TestFinalBytes(t *testing.T) { checkPages(t, iotest.DataErrReader(strings.NewReader(valid))) }
func TestTrailing(t *testing.T)   { reject(t, valid+" null") }
func TestOversize(t *testing.T)   { reject(t, valid+strings.Repeat(" ", maxBytes+1-len(valid))) }
func TestDuplicate(t *testing.T)  { reject(t, `{"pages":1,"\u0070ages":2}`) }
func TestExactName(t *testing.T)  { reject(t, `{"Pages":8}`) }
func TestUnknown(t *testing.T)    { reject(t, `{"pages":1,"preview":true}`) }
func TestReadFailure(t *testing.T) {
	n, err := pages(iotest.ErrReader(io.ErrUnexpectedEOF))
	if n != 0 || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("read error lost: %d, %v", n, err)
	}
}
