// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"io"
	"testing"
)

type truncated struct {
	err error
}

func (w truncated) Write(_ []byte) (int, error) {
	return 1, w.err
}

func TestCLI(t *testing.T) {
	var dst bytes.Buffer
	for _, args := range [][]string{nil, {"0", "1"}, {"65536"}} {
		if code := run(args, &dst); code != 2 || dst.Len() != 0 {
			t.Fatalf("bad arguments %q returned %d with %d bytes", args, code, dst.Len())
		}
	}
	args := []string{"258"}
	if code := run(args, &dst); code != 0 || dst.String() != "\x01\x02" {
		t.Fatalf("encoded count returned %d with bytes %x", code, dst.Bytes())
	}
	for _, writer := range []truncated{{io.ErrClosedPipe}, {nil}} {
		if run(args, writer) != 1 {
			t.Error("short write passed")
		}
	}
}
