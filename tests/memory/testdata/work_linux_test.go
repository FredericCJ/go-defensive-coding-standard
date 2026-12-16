// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"syscall"
	"testing"
)

func TestChunkBounds(t *testing.T) {
	for _, candidate := range []bool{false, true} {
		w := &workload{id: "B17", candidate: candidate}
		if err := w.init(); err != nil {
			t.Fatal(err)
		}
		limit := len(w.source) / chunkSize
		for _, count := range []int{math.MinInt, -1, limit + 1, math.MaxInt/chunkSize + 1, math.MaxInt} {
			if _, err := w.appendChunks(count); !errors.Is(err, errSize) || w.scratch != nil {
				t.Fatal("bad chunk count accepted", count)
			}
		}
		if _, err := w.step(0, chunkSize+1); !errors.Is(err, errSize) {
			t.Fatal("partial chunk accepted")
		}
		for _, count := range []int{0, 1, limit} {
			if _, err := w.appendChunks(count); err != nil || len(w.scratch) != count*chunkSize {
				t.Fatal("valid chunk count rejected", count)
			}
		}
	}
}

func TestRegion(t *testing.T) {
	var r region
	for _, n := range []int{math.MinInt, -1, 0, page - 1, regionSize + 1, regionSize + page, math.MaxInt} {
		if !errors.Is(r.acquire(n, mapBytes, syscall.Munmap), errSize) {
			t.Fatal("accepted invalid size", n)
		}
	}
	fail := func(int) ([]byte, error) { return nil, syscall.ENOMEM }
	if !errors.Is(r.acquire(page, fail, syscall.Munmap), syscall.ENOMEM) || r.external() != 0 {
		t.Fatal("allocation failure")
	}
	attempts := 0
	retry := func(data []byte) error {
		attempts++
		if attempts == 1 {
			return syscall.EBUSY
		}
		return syscall.Munmap(data)
	}
	if err := r.acquire(page, mapBytes, retry); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.close(); err != nil {
			t.Error(err)
		}
	})
	if !errors.Is(r.acquire(page, mapBytes, retry), errSize) || r.external() != page {
		t.Fatal("double ownership")
	}
	if _, err := r.use(0); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(r.close(), syscall.EBUSY) || r.external() != page {
		t.Fatal("lost allocation after failed close")
	}
	if _, err := r.use(0); !errors.Is(err, errClosed) {
		t.Fatal("failed close allows access")
	}
	for range 2 {
		if err := r.close(); err != nil {
			t.Fatal(err)
		}
	}
	if attempts != 2 || r.external() != 0 {
		t.Fatal("cleanup count")
	}
	if _, err := r.use(0); !errors.Is(err, errClosed) {
		t.Fatal("use after close")
	}
	if err := r.acquire(page, mapBytes, retry); err == nil {
		t.Fatal("reopened closed owner")
	}
}

func TestInterruptedOwner(t *testing.T) {
	// Synchronous construction with rollback after the mapping succeeds.
	for _, stop := range []error{context.Canceled, errors.New("setup failed")} {
		var r region
		calls := 0
		run := func() (err error) {
			release := func(b []byte) error { calls++; return syscall.Munmap(b) }
			if err = r.acquire(page, mapBytes, release); err != nil {
				return err
			}
			defer func() { err = errors.Join(err, r.close()) }()
			return stop
		}
		if err := run(); !errors.Is(err, stop) || calls != 1 || r.external() != 0 {
			t.Fatal("interrupted release", err)
		}
	}
}

func TestFreshBorrow(t *testing.T) {
	w := &workload{id: "B19", candidate: true}
	if err := w.init(); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{8192, 4096, 8192} {
		for i := range w.source[:n] {
			w.source[i] = byte((n / 1024) & 0xff)
		}
		w.transform(n)
		saved := w.scratch[:cap(w.scratch)]
		if len(saved) != 8192 || !bytes.Equal(saved, make([]byte, len(saved))) {
			t.Fatal("stale borrower data")
		}
	}
}

func TestEquivalent(t *testing.T) {
	for _, id := range []string{"B17", "B18", "B19", "B20", "B21", "B22"} {
		t.Run(id, func(t *testing.T) {
			a, b := &workload{id: id}, &workload{id: id, candidate: true}
			for _, w := range []*workload{a, b} {
				if err := w.init(); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := w.storage.close(); err != nil {
						t.Error(err)
					}
				})
			}
			for i, n := range []int{8192, 131072, 8192} {
				left, e1 := a.step(i, n)
				right, e2 := b.step(i, n)
				if e1 != nil || e2 != nil || left != right {
					t.Fatal("mismatch", i, e1, e2)
				}
				if id == "B19" {
					saved := b.scratch[:cap(b.scratch)]
					if len(saved) > scratchCap || !bytes.Equal(saved, make([]byte, len(saved))) {
						t.Fatal("retained scratch")
					}
				}
				if id == "B20" && cap(b.ring[i]) != 64 {
					t.Fatal("unbounded record")
				}
			}
		})
	}
}

func BenchmarkWork(b *testing.B) {
	for _, id := range []string{"B17", "B19"} {
		b.Run(id, func(b *testing.B) {
			w := &workload{id: id, candidate: os.Getenv("VARIANT") == "B"}
			if err := w.init(); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := w.step(0, 8192); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
