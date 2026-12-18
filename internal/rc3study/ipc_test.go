// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

//go:build linux

package rc3study

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"slices"
	"testing"
	"testing/iotest"
	"time"
)

// The supervisor starts one fresh worker per generation. Each reads
// exactly one request from stdin and replies on inherited descriptor 3.
// The test framework owns stdout and stderr.
func serveOneIPC(t *testing.T) {
	t.Helper()
	reply := os.NewFile(3, "reply")
	if reply == nil {
		t.Fatal("missing reply pipe")
	}
	t.Cleanup(func() {
		if err := reply.Close(); err != nil {
			t.Error(err)
		}
	})
	var request [2]byte
	if _, err := io.ReadFull(os.Stdin, request[:]); err != nil {
		t.Fatal(err)
	}
	// Same operation number, different result on the replacement worker.
	result := "new"
	if request[0] == 1 {
		result = "old"
	}
	frame := append([]byte{0, 5, request[0], request[1]}, result...)
	if n, err := reply.Write(frame); err != nil || n != len(frame) {
		t.Fatalf("reply wrote %d bytes: %v", n, err)
	}
}

func launchIPC(t *testing.T, generation byte) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := read.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	cmd := exec.CommandContext(ctx, "/proc/self/exe", "-test.run=^TestIPCWorkerRestart$", "-test.timeout=10s", "--", "ipc-worker")
	cmd.Env = []string{}
	cmd.Stdin = bytes.NewReader([]byte{generation, 17})
	cmd.ExtraFiles = []*os.File{write}
	// The entire seven-byte reply fits in an empty pipe. Waiting before
	// reading deliberately leaves the response queued across worker exit.
	runErr := cmd.Run()
	if err = errors.Join(runErr, write.Close()); err != nil {
		t.Fatal(err)
	}
	var packet [7]byte
	if _, err = io.ReadFull(read, packet[:]); err != nil {
		t.Fatal(err)
	}
	var extra [1]byte
	if _, err = io.ReadFull(read, extra[:]); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF after seven-byte reply, got %v", err)
	}
	return packet[:]
}

type ipcReply struct {
	generation, operation byte
	result                string
}

// Mutant: assume the first read contains one complete frame. It can
// drop a second frame, publish a short result or miss the header.
func readOnceIPC(r io.Reader) (ipcReply, bool) {
	var packet [16]byte
	n, err := r.Read(packet[:])
	if err != nil || n < 5 {
		return ipcReply{}, false
	}
	end := min(n, 2+int(binary.BigEndian.Uint16(packet[:2])))
	if end < 5 {
		return ipcReply{}, false
	}
	return ipcReply{packet[2], packet[3], string(packet[4:end])}, true
}

// The protocol allows at most two replies in one atomic batch. The body
// holds two routing bytes followed by one to six bytes of result data.
func readIPCBatch(r io.Reader) ([]ipcReply, error) {
	var batch []ipcReply
	for {
		var header [2]byte
		if _, err := io.ReadFull(r, header[:]); err != nil {
			if errors.Is(err, io.EOF) && len(batch) > 0 {
				return batch, nil
			}
			return nil, err
		}
		var body [8]byte
		size := int(binary.BigEndian.Uint16(header[:]))
		if size < 3 || size > len(body) || len(batch) == 2 {
			return nil, errors.New("invalid frame size or batch count")
		}
		if _, err := io.ReadFull(r, body[:size]); err != nil {
			return nil, err
		}
		batch = append(batch, ipcReply{body[0], body[1], string(body[2:size])})
	}
}

func resolveIPC(batch []ipcReply, generation, operation byte, checkGeneration bool) (string, bool) {
	var result string
	for _, row := range batch {
		if row.operation != operation || checkGeneration && row.generation != generation {
			continue
		}
		if result != "" {
			return "", false
		}
		result = row.result
	}
	return result, result != ""
}

func TestIPCWorkerRestart(t *testing.T) {
	if args := flag.Args(); len(args) == 1 && args[0] == "ipc-worker" {
		serveOneIPC(t)
		return
	}
	old := launchIPC(t, 1)
	fresh := launchIPC(t, 2)
	// The supervisor held the old response until after replacement.
	// Control the stream segmentation independently of pipe scheduling.
	both := slices.Concat(old, fresh)
	if _, ok := readOnceIPC(iotest.OneByteReader(bytes.NewReader(fresh))); ok {
		t.Fatal("expected the one-read decoder to miss the fragmented header")
	}
	if first, ok := readOnceIPC(bytes.NewReader(both)); !ok || first.result != "old" {
		t.Fatal("expected the one-read decoder to drop the coalesced second reply")
	}
	if partial, ok := readOnceIPC(bytes.NewReader(fresh[:6])); !ok || partial.result != "ne" {
		t.Fatal("expected the one-read decoder to publish a truncated result")
	}
	want := []ipcReply{{1, 17, "old"}, {2, 17, "new"}}
	for _, r := range []io.Reader{bytes.NewReader(both), iotest.OneByteReader(bytes.NewReader(both))} {
		batch, err := readIPCBatch(r)
		if err != nil || !slices.Equal(batch, want) {
			t.Fatalf("lost a reply: %v, %v", batch, err)
		}
		if v, ok := resolveIPC(batch[:1], 2, 17, false); !ok || v != "old" {
			t.Fatal("expected operation-only routing to accept the late reply")
		}
		if _, ok := resolveIPC(batch[:1], 2, 17, true); ok {
			t.Fatal("stale peer completed a new operation")
		}
		if v, ok := resolveIPC(batch, 2, 17, true); !ok || v != "new" {
			t.Fatal("current peer could not complete its operation")
		}
		if _, ok := resolveIPC(batch, 2, 18, true); ok {
			t.Fatal("a different operation completed")
		}
	}
	for _, bad := range [][]byte{nil, {0, 2, 2, 17}, {0, 9, 2, 17, 1, 2, 3, 4, 5, 6, 7}, {0xff, 0xff}, slices.Concat(both, fresh)} {
		if batch, err := readIPCBatch(bytes.NewReader(bad)); err == nil || batch != nil {
			t.Fatal("published an invalid batch")
		}
	}
	for cut := 1; cut < len(fresh); cut++ {
		if batch, err := readIPCBatch(bytes.NewReader(both[:len(old)+cut])); err == nil || batch != nil {
			t.Fatalf("published a partial batch at byte %d of second reply", cut)
		}
	}
}
