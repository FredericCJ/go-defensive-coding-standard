// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package lessons

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"testing/synctest"
)

// The final read may return another useful fragment and a terminal error
// together. The script permits one empty read before the first fragment.
type fragments struct {
	remaining []byte
	width     int
	pause     bool
	withLast  bool
	terminal  error
}

func (r *fragments) Read(dst []byte) (int, error) {
	if r.pause {
		r.pause = false
		return 0, nil
	}
	if len(r.remaining) == 0 {
		return 0, r.terminal
	}
	n := copy(dst, r.remaining[:min(r.width, len(r.remaining))])
	r.remaining = r.remaining[n:]
	if len(r.remaining) == 0 && r.withLast {
		return n, r.terminal
	}
	return n, nil
}

func consume(r io.Reader) ([]byte, error) {
	var scratch [31]byte
	var data []byte
	for idle := 0; idle < 3; {
		n, err := r.Read(scratch[:])
		if n > 0 {
			data = append(data, scratch[:n]...)
			idle = 0
		} else {
			idle++
		}
		if errors.Is(err, io.EOF) {
			return data, nil
		}
		if err != nil {
			return data, err
		}
	}
	return data, io.ErrNoProgress
}

func FuzzRC2ShortIO(f *testing.F) {
	for i := byte(0); i < 8; i++ {
		f.Add([]byte("a\x00bc"), byte(1), i)
	}
	f.Add([]byte{}, byte(0), byte(4))
	f.Fuzz(func(t *testing.T, data []byte, width, flags byte) {
		if len(data) > 4096 {
			return
		}
		r := fragments{remaining: data, width: 1 + int(width), pause: flags&1 != 0, withLast: flags&2 != 0, terminal: io.EOF}
		var want error
		if flags&4 != 0 {
			r.terminal = io.ErrUnexpectedEOF
			want = io.ErrUnexpectedEOF
		}
		got, err := consume(&r)
		if !errors.Is(err, want) || !bytes.Equal(got, data) {
			t.Fatalf("lost data or terminal error: bytes=%d error=%v", len(got), err)
		}
	})
}

// Retain a view independently of the borrowed owner and wipe the entire
// backing region, including bytes beyond the final logical length.
func finishBorrow(buffer []byte, begin, end int) []byte {
	snapshot := slices.Clone(buffer[begin:end:end])
	clear(buffer[:cap(buffer)])
	return snapshot
}

func FuzzRC2Ownership(f *testing.F) {
	f.Add([]byte("secret"), uint16(0), uint16(6), byte(1))
	f.Add([]byte{}, uint16(1), uint16(1), byte(0))
	f.Add([]byte("data"), uint16(3), uint16(1), byte(32))
	f.Fuzz(func(t *testing.T, data []byte, a, b uint16, tail byte) {
		if len(data) > 4096 {
			return
		}
		start, stop := int(a)%(len(data)+1), int(b)%(len(data)+1)
		begin, end := min(start, stop), max(start, stop)
		store := bytes.Repeat([]byte{0x5a}, len(data)+int(tail))
		copy(store, data)
		value := finishBorrow(store[:len(data)], begin, end)
		if bytes.Count(store, []byte{0}) != len(store) {
			t.Fatal("residual bytes reachable through capacity")
		}
		for i := range store {
			store[i] = 0x7f
		}
		if !bytes.Equal(value, data[begin:end]) {
			t.Fatal("snapshot changed across handoff")
		}
		if len(value) > 0 {
			value[0] ^= 0xff
			if store[begin] != 0x7f {
				t.Fatal("new tenant visible through stale view")
			}
		}
	})
}

// Only one actor is unblocked at a time. A cancellation cuts off admission
// at a known handoff boundary, without any wall-clock timing assumptions.
func forward(ctx context.Context, in []byte, out chan<- byte, done chan<- int) {
	sent := 0
	defer close(out)
	for _, v := range in {
		select {
		case out <- v:
			sent++
		case <-ctx.Done():
			done <- sent
			return
		}
	}
	done <- sent
}

func FuzzRC2Cancellation(f *testing.F) {
	for _, cut := range []byte{0, 1, 8, 9, 255} {
		f.Add([]byte("students"), cut)
	}
	f.Add([]byte{}, byte(0))
	f.Fuzz(func(t *testing.T, data []byte, cut byte) {
		if len(data) > 128 {
			return
		}
		synctest.Test(t, func(st *testing.T) {
			ctx, cancel := context.WithCancel(st.Context())
			defer cancel()
			out := make(chan byte)
			done := make(chan int, 1)
			go forward(ctx, data, out, done)
			n := min(int(cut), len(data))
			for i := range n {
				if v, ok := <-out; !ok || v != data[i] {
					st.Fatalf("item %d lost or reordered", i)
				}
			}
			synctest.Wait()
			cancel()
			synctest.Wait()
			select {
			case sent := <-done:
				if sent != n {
					st.Fatalf("published %d, expected %d", sent, n)
				}
			default:
				st.Fatal("sender still blocked after cancellation")
			}
			if _, open := <-out; open {
				st.Fatal("output still open after join")
			}
		})
	})
}

// A lost reply can cause the same operation to arrive again. The operation
// ID is local to a tenant. A changed request must never spend twice.
type booking struct{ tenant, operation byte }

type desk struct {
	free    [4]int
	charged map[booking]int
}

func (d *desk) reserve(key booking, n int) bool {
	if prior, ok := d.charged[key]; ok {
		return prior == n
	}
	if n > d.free[key.tenant] {
		return false
	}
	d.free[key.tenant] -= n
	d.charged[key] = n
	return true
}

type receipt struct {
	key      booking
	quantity int
}

// Reconstruct the per-tenant stock from the immutable receipt journal.
// The reference deliberately uses no mutable balance or idempotency map.
func journal(log []receipt, key booking, n int) ([]receipt, bool) {
	used := 0
	for _, row := range log {
		if row.key == key {
			return log, row.quantity == n
		}
		if row.key.tenant == key.tenant {
			used += row.quantity
		}
	}
	if used+n > 40 {
		return log, false
	}
	return append(log, receipt{key: key, quantity: n}), true
}

func FuzzRC2Replay(f *testing.F) {
	f.Add([]byte{0x80, 0, 0x20, 0x01})
	f.Add([]byte{0x7c, 0x78, 0x74, 0x70, 0x6c, 0x68, 0x64, 0x60})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, script []byte) {
		if len(script) > 128 {
			return
		}
		d := desk{free: [4]int{40, 40, 40, 40}, charged: make(map[booking]int)}
		var log []receipt
		for i, op := range script {
			key := booking{tenant: op & 3, operation: (op >> 2) & 7}
			n := 1 + 4*int((op>>5)&3)
			var accepted bool
			log, accepted = journal(log, key, n)
			if got := d.reserve(key, n); got != accepted {
				t.Fatalf("decision differs on operation %d", i)
			}
			if op&0x80 != 0 && d.reserve(key, n) != accepted {
				t.Fatal("lost reply changed outcome")
			}
			remaining := [4]int{40, 40, 40, 40}
			for _, row := range log {
				remaining[row.key.tenant] -= row.quantity
			}
			if d.free != remaining || len(log) != len(d.charged) {
				t.Fatalf("inventory or receipt mismatch at %d", i)
			}
		}
	})
}
