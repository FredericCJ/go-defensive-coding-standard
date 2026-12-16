// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"errors"
	"hash/crc32"
	"syscall"
)

const (
	chunkSize  = 512
	regionSize = 8 << 20
	scratchCap = 16 << 10
	nodeCount  = 1 << 18
	page       = 4096
)

var (
	errSize   = errors.New("region exceeds the owner's budget or has invalid size")
	errClosed = errors.New("region closed or pending cleanup")
)

// One synchronous owner per process. Neither a view nor a pointer leaves
// this adapter. A failed unmap quarantines the region until close is retried.
type region struct {
	data   []byte
	drop   func([]byte) error
	sealed bool
}

func mapBytes(size int) ([]byte, error) {
	return syscall.Mmap(-1, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
}

func (r *region) acquire(size int, alloc func(int) ([]byte, error), drop func([]byte) error) error {
	if size <= 0 || size > regionSize || size%page != 0 || len(r.data) != 0 || r.sealed {
		return errSize
	}
	data, err := alloc(size)
	if err != nil {
		return err
	}
	r.data, r.drop = data, drop
	touch(data)
	return nil
}

func (r *region) use(i int) (uint32, error) {
	if r.sealed || len(r.data) == 0 || i < 0 {
		return 0, errClosed
	}
	start := (i % (len(r.data) / page)) * page
	buf := r.data[start : start+page]
	buf[0] = byte(i % 251)
	return crc32.ChecksumIEEE(buf), nil
}

func (r *region) close() error {
	r.sealed = true
	if r.data == nil {
		return nil
	}
	if r.drop != nil {
		if err := r.drop(r.data); err != nil {
			return err
		}
	}
	r.data = nil
	return nil
}

func (r *region) external() int {
	if r.drop != nil {
		return len(r.data)
	}
	return 0
}

func touch(b []byte) {
	for i := 0; i < len(b); i += page {
		b[i] = 1
	}
}

type node struct {
	next  *node
	value uint64
}

type index uint64

type indexed struct {
	next  index
	value uint64
}

type workload struct {
	id                    string
	candidate             bool
	linked                []node
	table                 []indexed
	source, scratch, live []byte
	ring                  [128][]byte
	storage               region
}

func (w *workload) init() error {
	switch w.id {
	case "B17", "B19", "B20":
		w.source = bytes.Repeat([]byte{17, 11}, 64<<10)
	case "B18":
		if w.candidate {
			w.table = make([]indexed, nodeCount)
			for i := range w.table {
				w.table[i] = indexed{index((i + 1) % nodeCount), uint64(i)}
			}
		} else {
			w.linked = make([]node, nodeCount)
			for i := range w.linked {
				w.linked[i] = node{&w.linked[(i+1)%nodeCount], uint64(i)}
			}
		}
	case "B21":
		w.live = make([]byte, 20<<20)
		touch(w.live)
	case "B22":
		if w.candidate {
			return w.storage.acquire(regionSize, mapBytes, syscall.Munmap)
		}
		return w.storage.acquire(regionSize, func(n int) ([]byte, error) { return make([]byte, n), nil }, nil)
	default:
		return errors.New("unknown workload")
	}
	return nil
}

// One operation at a time. Bound the payload by the owned input before
// multiplying. Backing-array growth also counts against the trial peak.
func (w *workload) appendChunks(count int) (uint32, error) {
	if count < 0 || count > len(w.source)/chunkSize {
		return 0, errSize
	}
	n := count * chunkSize
	var b []byte
	if w.candidate {
		b = make([]byte, 0, n)
	}
	for i := 0; i < n; i += chunkSize {
		b = append(b, w.source[i:i+chunkSize]...)
	}
	w.scratch = b
	return crc32.ChecksumIEEE(b), nil
}

func (w *workload) traverse(i, steps int) uint32 {
	var sum uint64
	if w.candidate {
		// The node count is a power of two and steps originate in the bounded driver.
		cursor := index(i & (nodeCount - 1))
		for range steps {
			entry := w.table[cursor]
			sum += entry.value
			cursor = entry.next
		}
	} else {
		cursor := &w.linked[i%nodeCount]
		for range steps {
			sum += cursor.value
			cursor = cursor.next
		}
	}
	return uint32(sum % (1 << 32))
}

func (w *workload) transform(n int) uint32 {
	if !w.candidate || cap(w.scratch) < n {
		w.scratch = make([]byte, n)
	}
	b := w.scratch[:n]
	copy(b, w.source)
	sum := crc32.ChecksumIEEE(b)
	if w.candidate && cap(b) <= scratchCap {
		clear(b)
		w.scratch = b[:0]
	} else {
		w.scratch = nil
	}
	return sum
}

// n is either 8 KiB or 128 KiB. The larger size represents a burst.
func (w *workload) step(i, n int) (uint32, error) {
	switch w.id {
	case "B17":
		if n%chunkSize != 0 {
			return 0, errSize
		}
		return w.appendChunks(n / chunkSize)
	case "B18":
		return w.traverse(i*256, n/32), nil
	case "B19":
		return w.transform(n), nil
	case "B20":
		frame := bytes.Clone(w.source[:n])
		view := frame[:64:64]
		if w.candidate {
			view = bytes.Clone(view)
		}
		w.ring[i%len(w.ring)] = view
		return crc32.ChecksumIEEE(view), nil
	case "B21":
		w.scratch = make([]byte, 64<<10+n)
		touch(w.scratch)
		return crc32.ChecksumIEEE(w.scratch), nil
	case "B22":
		var sum uint32
		for j := range n / page {
			value, err := w.storage.use(i*2 + j)
			if err != nil {
				return 0, err
			}
			sum += value
		}
		return sum, nil
	default:
		return 0, errors.New("unknown workload")
	}
}
