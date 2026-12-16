// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Command continuous exercises a bounded request worker in one process through shutdown.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math/bits"
	"os"
	"runtime"
	"runtime/metrics"
	"strconv"
	"strings"
	"time"
)

const capacity = 32

type request struct {
	sequence int
	body     []byte
	sent     time.Time
}

type result struct {
	sequence int
	checksum uint32
	sent     time.Time
}

type service struct {
	in  chan request
	out chan result
}

func start() *service {
	s := &service{make(chan request, capacity), make(chan result, capacity)}
	go func() {
		defer close(s.out)
		for r := range s.in {
			s.out <- result{r.sequence, crc32.ChecksumIEEE(r.body), r.sent}
		}
	}()
	return s
}

type phase struct {
	Duration   int64      `json:"durationNs"`
	Ops        int        `json:"operations"`
	Errors     int        `json:"errors"`
	Timeouts   int        `json:"timeouts"`
	Latency    [][2]int64 `json:"latencyNs"`
	Bytes      uint64     `json:"allocatedBytes"`
	Objects    uint64     `json:"allocations"`
	Live       uint64     `json:"liveBytes"`
	Scan       uint64     `json:"scannableBytes"`
	Cycles     uint64     `json:"gcCycles"`
	CPU        float64    `json:"gcCPUSeconds"`
	Runtime    uint64     `json:"runtimeBytes"`
	RSS        uint64     `json:"rssBytes"`
	PeakRSS    uint64     `json:"peakRSSBytes"`
	Cgroup     uint64     `json:"cgroupBytes"`
	PeakCgroup uint64     `json:"peakCgroupBytes"`
	External   uint64     `json:"peakExternalBytes"`
}

// Each owner transfers a distinct frame. The queue bound also limits pending replies.
func (s *service) exercise(p *phase, count, width, window int, drain bool) error {
	if window < 1 || window > capacity || count < window || width < 1 || width > 32768 || (drain && count != window) {
		return fmt.Errorf("invalid load shape")
	}
	body := make([]byte, width)
	for i := range body {
		body[i] = byte(i)
	}
	expected := crc32.ChecksumIEEE(body)
	submit := func(i int) {
		begin := time.Now()
		s.in <- request{i, bytes.Clone(body), begin}
	}
	for i := range window {
		submit(i)
	}
	if drain {
		close(s.in)
	}
	var buckets [64]int64
	for i := range count {
		reply, ok := <-s.out
		if !ok || reply.sequence != i || reply.checksum != expected {
			return fmt.Errorf("response mismatch at %d", i)
		}
		ns := time.Since(reply.sent).Nanoseconds()
		if ns <= 0 {
			return fmt.Errorf("nonpositive latency")
		}
		buckets[bits.Len64(uint64(ns)-1)]++
		if i+window < count {
			submit(i + window)
		}
	}
	if drain {
		if _, ok := <-s.out; ok {
			return fmt.Errorf("unexpected reply after close")
		}
	}
	p.Ops = count
	for bucket, n := range buckets {
		if n > 0 {
			p.Latency = append(p.Latency, [2]int64{1 << bucket, n})
		}
	}
	return nil
}

func read(name string) (string, error) {
	var raw []byte
	var err error
	switch name {
	case "memory.max":
		raw, err = os.ReadFile("/sys/fs/cgroup/memory.max")
	case "memory.swap.max":
		raw, err = os.ReadFile("/sys/fs/cgroup/memory.swap.max")
	case "memory.peak":
		raw, err = os.ReadFile("/sys/fs/cgroup/memory.peak")
	case "memory.current":
		raw, err = os.ReadFile("/sys/fs/cgroup/memory.current")
	case "memory.events":
		raw, err = os.ReadFile("/sys/fs/cgroup/memory.events")
	case "cpu.max":
		raw, err = os.ReadFile("/sys/fs/cgroup/cpu.max")
	case "cpuset.cpus.effective":
		raw, err = os.ReadFile("/sys/fs/cgroup/cpuset.cpus.effective")
	default:
		return "", fmt.Errorf("unknown cgroup counter %q", name)
	}
	return strings.TrimSpace(string(raw)), err
}

func number(name string) (uint64, error) {
	v, err := read(name)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(v, 10, 64)
}

func (p *phase) memory() error {
	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return err
	}
	for line := range strings.Lines(string(status)) {
		if !strings.HasPrefix(line, "VmRSS:") && !strings.HasPrefix(line, "VmHWM:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[2] != "kB" {
			return fmt.Errorf("unexpected RSS units")
		}
		n, parseErr := strconv.ParseUint(fields[1], 10, 54)
		if parseErr != nil {
			return parseErr
		}
		if fields[0] == "VmRSS:" {
			p.RSS = n * 1024
		} else {
			p.PeakRSS = n * 1024
		}
	}
	if p.Cgroup, err = number("memory.current"); err != nil {
		return err
	}
	p.PeakCgroup, err = number("memory.peak")
	return err
}

type sample struct {
	heap                          runtime.MemStats
	live, scan, automatic, forced uint64
	cpu                           float64
}

func (s *sample) take() {
	rows := []metrics.Sample{
		{Name: "/gc/heap/live:bytes"}, {Name: "/gc/scan/heap:bytes"},
		{Name: "/gc/cycles/automatic:gc-cycles"}, {Name: "/gc/cycles/forced:gc-cycles"},
		{Name: "/cpu/classes/gc/total:cpu-seconds"},
	}
	runtime.ReadMemStats(&s.heap)
	metrics.Read(rows)
	s.live = rows[0].Value.Uint64()
	s.scan = rows[1].Value.Uint64()
	s.automatic = rows[2].Value.Uint64()
	s.forced = rows[3].Value.Uint64()
	s.cpu = rows[4].Value.Float64()
}

func run() error {
	rows := make(map[string]phase)
	var s *service
	for _, cfg := range []struct {
		name                 string
		count, width, window int
	}{
		{"startup", 32, 4096, 8}, {"steady", 4096, 4096, 8}, {"burst", 4096, 32768, 32},
		{"recovery", 4096, 4096, 8}, {"drain", 32, 4096, 32},
	} {
		var row phase
		var before, after sample
		before.take()
		begin := time.Now()
		if cfg.name == "startup" {
			s = start()
		}
		if err := s.exercise(&row, cfg.count, cfg.width, cfg.window, cfg.name == "drain"); err != nil {
			return err
		}
		row.Duration = time.Since(begin).Nanoseconds()
		after.take()
		if after.forced != 0 {
			return fmt.Errorf("forced collection during %s", cfg.name)
		}
		row.Bytes = after.heap.TotalAlloc - before.heap.TotalAlloc
		row.Objects = after.heap.Mallocs - before.heap.Mallocs
		row.Cycles = after.automatic - before.automatic
		row.CPU = after.cpu - before.cpu
		row.Live, row.Scan = after.live, after.scan
		row.Runtime = after.heap.Sys - after.heap.HeapReleased
		if err := row.memory(); err != nil {
			return err
		}
		rows[cfg.name] = row
	}
	cgroup := map[string]string{}
	for _, k := range []string{"cpu.max", "cpuset.cpus.effective", "memory.events", "memory.max", "memory.swap.max"} {
		value, err := read(k)
		if err != nil {
			return err
		}
		cgroup[k] = value
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"go": runtime.Version(), "procs": runtime.GOMAXPROCS(0), "gc": os.Getenv("GOGC"),
		"limit": os.Getenv("GOMEMLIMIT"), "cgroup": cgroup, "phases": rows,
	})
}

func main() {
	if err := run(); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
