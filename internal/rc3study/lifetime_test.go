// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package rc3study

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

type rateBook struct{ cents int }

func transientLoader(build func() (*rateBook, error)) func() (*rateBook, error) {
	var once sync.Once
	var book *rateBook
	return func() (*rateBook, error) {
		// Only the first caller sees the construction failure.
		var err error
		once.Do(func() { book, err = build() })
		return book, err
	}
}

func TestInitializationReadiness(t *testing.T) {
	offline := errors.New("price feed offline")
	for _, preserve := range []bool{false, true} {
		attempts := 0
		build := func() (*rateBook, error) {
			attempts++
			if attempts == 1 {
				return nil, offline
			}
			return &rateBook{cents: 125}, nil
		}
		load := transientLoader(build)
		if preserve {
			load = sync.OnceValues(build)
		}
		if book, err := load(); book != nil || !errors.Is(err, offline) {
			t.Fatal("first reader missed the outage")
		}
		book, err := load()
		if attempts != 1 || book != nil {
			t.Fatal("reader retried or obtained an incomplete rate book")
		}
		if !preserve {
			if err != nil {
				t.Fatal("expected a false success on the second read")
			}
			continue
		}
		if !errors.Is(err, offline) {
			t.Fatal("failed generation lost its error")
		}
		// Only the owner installs a fresh generation for a retry.
		load = sync.OnceValues(build)
		for range 2 {
			next, loadErr := load()
			if loadErr != nil || next == nil || next.cents != 125 || attempts != 2 {
				t.Fatal("new generation failed to restore a stable rate")
			}
		}
	}
}

type grantSnapshot struct {
	revision uint64
	allowed  bool
}

type grantStore struct {
	mu      sync.Mutex
	current grantSnapshot
	cutoff  atomic.Uint64
	cache   atomic.Pointer[grantSnapshot]
}

func (s *grantStore) permits(checkRevision bool) (allowed, usedCache bool) {
	if s.mu.TryLock() {
		defer s.mu.Unlock()
		return s.current.allowed, false
	}
	// No read of current is allowed on this path. The cache is immutable
	// and the independent cutoff defines the instant of the read decision.
	view := s.cache.Load()
	return view != nil && view.allowed && (!checkRevision || view.revision >= s.cutoff.Load()), true
}

func TestRevokedSnapshot(t *testing.T) {
	prior := grantSnapshot{revision: 1, allowed: true}
	s := grantStore{current: prior}
	s.cache.Store(&prior)
	s.cutoff.Store(prior.revision)
	if ok, cached := s.permits(true); !ok || cached {
		t.Fatal("an active grant must allow the read")
	}
	committed := make(chan struct{})
	refresh := make(chan struct{})
	var writer sync.WaitGroup
	writer.Go(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		next := grantSnapshot{revision: 2}
		s.current = next
		s.cutoff.Store(next.revision)
		close(committed)
		<-refresh
		s.cache.Store(&next)
	})
	<-committed
	bad, firstFallback := s.permits(false)
	good, secondFallback := s.permits(true)
	close(refresh)
	writer.Wait()
	if !firstFallback || !secondFallback || !bad || good {
		t.Fatal("expected only the unchecked cache to authorize after revocation")
	}
	if ok, cached := s.permits(true); ok || cached {
		t.Fatal("revocation lost after refresh")
	}
}

const imageBytes = 64 << 10

// A reload can afford one full image and half an image of headroom.
// Every accepted load allocates a fresh image, even with an empty cache.
func loadImage(charged int) []byte {
	const limit = 96 << 10
	if charged < 0 || charged > limit-imageBytes {
		return nil
	}
	return make([]byte, imageBytes)
}

func TestReloadAdmission(t *testing.T) {
	for _, fullCharge := range []bool{false, true} {
		old := loadImage(0)
		if len(old) != imageBytes {
			t.Fatal("initial image rejected")
		}
		old[0] = 73
		charged := cap(old[:1:1])
		if fullCharge {
			charged = cap(old)
		}
		resume := make(chan struct{})
		lastRead := make(chan byte)
		// The one-byte borrow remains live through the admission decision.
		// The observer knows the original allocation size independently.
		go func(view []byte) {
			<-resume
			lastRead <- view[0]
		}(old[:1:1])
		old = nil
		next := loadImage(charged)
		overlap := imageBytes + len(next)
		close(resume)
		if <-lastRead != 73 {
			t.Fatal("borrow changed during reload")
		}
		if !fullCharge {
			if overlap != 128<<10 {
				t.Fatalf("expected overlapping images, got %d bytes", overlap)
			}
			continue
		}
		if next != nil || overlap != imageBytes {
			t.Fatal("accepted an over-budget reload")
		}
		if fresh := loadImage(0); len(fresh) != imageBytes {
			t.Fatal("capacity did not recover after the last borrow")
		}
	}
}
