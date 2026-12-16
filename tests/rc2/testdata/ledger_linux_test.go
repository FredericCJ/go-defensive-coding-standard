// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"context"
	"errors"
	"os"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
)

type disposition int

const (
	uncertain disposition = iota
	retained
	consumed
)

var (
	errDenied = errors.New("admission denied")
	errDrop   = errors.New("release fault")
)

// One region, one admission ledger. Acquisition is single-threaded before
// publication. Every outstanding user must leave before the first release.
type owner struct {
	mu            sync.Mutex
	users         sync.WaitGroup
	seal          chan struct{}
	data          []byte
	charged, high int
	closing       bool

	releaseMu sync.Mutex
	release   func([]byte) (disposition, error)
	terminal  error
}

func (o *owner) acquire(n, limit int, allocate func(int) ([]byte, error)) error {
	if n <= 0 || n > limit || o.charged != 0 || o.closing {
		return errDenied
	}
	o.charged = n
	o.high = max(o.high, n)
	data, err := allocate(n)
	if err != nil {
		o.charged = 0
		return err
	}
	o.data = data
	o.seal = make(chan struct{})
	return nil
}

// The borrower observes a byte from native storage and then holds the
// lease until cancellation. No raw view can escape the adapter.
func (o *owner) readUntil(ctx context.Context, entered chan<- byte) error {
	o.mu.Lock()
	if o.closing || len(o.data) == 0 {
		o.mu.Unlock()
		return errDenied
	}
	o.users.Add(1)
	o.mu.Unlock()
	defer o.users.Done()
	entered <- o.data[0]
	<-ctx.Done()
	return ctx.Err()
}

func (o *owner) close() error {
	o.releaseMu.Lock()
	defer o.releaseMu.Unlock()
	o.mu.Lock()
	if !o.closing {
		o.closing = true
		if o.seal != nil {
			close(o.seal)
		}
	}
	o.mu.Unlock()
	o.users.Wait()
	if o.data == nil {
		return o.terminal
	}
	outcome, err := o.release(o.data)
	switch outcome {
	case retained:
		// The fixture allocator explicitly permits a retry in this case.
		return err
	case consumed:
		o.charged = 0
	case uncertain:
		// Do not retry, reuse or report a zero balance.
	default:
		err = errors.Join(err, errors.New("unrecognized release disposition"))
	}
	o.terminal = err
	o.data = nil
	return err
}

func TestB33Borrowers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		o := owner{release: func(data []byte) (disposition, error) {
			calls++
			if err := syscall.Munmap(data); err != nil {
				return uncertain, err
			}
			return consumed, nil
		}}
		page := os.Getpagesize()
		err := o.acquire(page, page, func(n int) ([]byte, error) {
			return syscall.Mmap(-1, 0, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
		})
		if err != nil {
			t.Fatal(err)
		}
		o.data[0] = 42
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		entered := make(chan byte)
		left := make(chan error, 1)
		go func() { left <- o.readUntil(ctx, entered) }()
		if <-entered != 42 {
			t.Fatal("MEM-12 unexpected data")
		}
		closed := make(chan error, 2)
		go func() { closed <- o.close() }()
		<-o.seal
		synctest.Wait()
		if calls != 0 || o.charged != page || len(closed) != 0 {
			t.Fatal("MEM-12 live borrower released")
		}
		if !errors.Is(o.readUntil(ctx, entered), errDenied) {
			t.Fatal("MEM-12 new borrow while closing")
		}
		// Do not call synctest.Wait while a second closer could be
		// waiting on a mutex. A mutex wait is not durably blocked.
		go func() { closed <- o.close() }()
		cancel()
		if !errors.Is(<-left, context.Canceled) {
			t.Fatal("MEM-12 cancellation")
		}
		for range 2 {
			if err := <-closed; err != nil {
				t.Fatal(err)
			}
		}
		if calls != 1 || o.charged != 0 || o.high != page || o.data != nil {
			t.Fatal("MEM-13 closing balance")
		}
	})
}

func TestB33Accounting(t *testing.T) {
	const quota = 64
	var o owner
	attempts := 0
	failed := func(n int) ([]byte, error) {
		attempts++
		if o.charged != n {
			t.Fatal("MEM-13 missing reservation")
		}
		return nil, syscall.ENOMEM
	}
	if !errors.Is(o.acquire(quota+1, quota, failed), errDenied) || attempts != 0 {
		t.Fatal("MEM-13 over budget")
	}
	if !errors.Is(o.acquire(quota, quota, failed), syscall.ENOMEM) || o.charged != 0 || attempts != 1 {
		t.Fatal("MEM-13 reservation lost")
	}
}

// Inject ownership dispositions with Go buffers. Never induce ambiguous
// lifetime or double unmapping on the actual kernel mapping.
func TestB33ReleaseOutcomes(t *testing.T) {
	for _, outcome := range []disposition{consumed, uncertain, retained} {
		calls := 0
		o := owner{release: func([]byte) (disposition, error) {
			calls++
			if calls == 1 {
				return outcome, errDrop
			}
			return consumed, nil
		}}
		if err := o.acquire(4, 4, func(n int) ([]byte, error) { return make([]byte, n), nil }); err != nil {
			t.Fatal(err)
		}
		if !errors.Is(o.close(), errDrop) {
			t.Fatal("MEM-12 concealed error")
		}
		if !errors.Is(o.readUntil(t.Context(), nil), errDenied) {
			t.Fatal("MEM-12 invalid reuse")
		}
		second := o.close()
		switch outcome {
		case retained:
			if second != nil || calls != 2 || o.charged != 0 {
				t.Fatal("MEM-12 retained ownership")
			}
		case consumed:
			if !errors.Is(second, errDrop) || calls != 1 || o.charged != 0 {
				t.Fatal("MEM-12 consumed ownership")
			}
		case uncertain:
			if !errors.Is(second, errDrop) || calls != 1 || o.charged != 4 || o.data != nil {
				t.Fatal("MEM-12 unknown ownership")
			}
		default:
			t.Fatalf("unrecognized release disposition %d", outcome)
		}
	}
}
