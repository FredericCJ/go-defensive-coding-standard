// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Command work measures a single controlled allocation strategy.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"time"
)

type snapshot struct {
	cycles, live, scan       uint64
	gcSeconds, assistSeconds float64
}

func sample() snapshot {
	m := []metrics.Sample{
		{Name: "/gc/cycles/automatic:gc-cycles"}, {Name: "/gc/heap/live:bytes"},
		{Name: "/gc/scan/heap:bytes"}, {Name: "/cpu/classes/gc/total:cpu-seconds"},
		{Name: "/cpu/classes/gc/mark/assist:cpu-seconds"},
	}
	metrics.Read(m)
	return snapshot{
		m[0].Value.Uint64(), m[1].Value.Uint64(), m[2].Value.Uint64(),
		m[3].Value.Float64(), m[4].Value.Float64(),
	}
}

type observation struct {
	Ops                    int
	Digest                 uint64 `json:",string"`
	Ns, P50Ns, P99Ns       int64
	Bytes, Objects, AutoGC uint64
	GCNs, AssistNs         int64
	CheckpointNs           int64
	Live, Scan             uint64
	External               int
	RSS, Cgroup            int64
}

func cgroup(key string) (string, error) {
	var b []byte
	var err error
	switch key {
	case "memory.max":
		b, err = os.ReadFile("/sys/fs/cgroup/memory.max")
	case "memory.swap.max":
		b, err = os.ReadFile("/sys/fs/cgroup/memory.swap.max")
	case "memory.peak":
		b, err = os.ReadFile("/sys/fs/cgroup/memory.peak")
	case "memory.current":
		b, err = os.ReadFile("/sys/fs/cgroup/memory.current")
	case "memory.events":
		b, err = os.ReadFile("/sys/fs/cgroup/memory.events")
	case "cpu.max":
		b, err = os.ReadFile("/sys/fs/cgroup/cpu.max")
	case "cpuset.cpus.effective":
		b, err = os.ReadFile("/sys/fs/cgroup/cpuset.cpus.effective")
	default:
		return "", fmt.Errorf("unknown cgroup counter %q", key)
	}
	return strings.TrimSpace(string(b)), err
}

// Read the peak for the benchmark's own address space. A resource-usage
// counter inherited across exec can include the container launcher.
func highWater() (int64, error) {
	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0, err
	}
	for line := range bytes.Lines(status) {
		if bytes.HasPrefix(line, []byte("VmHWM:")) {
			fields := bytes.Fields(line)
			if len(fields) == 3 && string(fields[2]) == "kB" {
				kib, e := strconv.ParseInt(string(fields[1]), 10, 64)
				return kib * 1024, e
			}
		}
	}
	return 0, errors.New("absent RSS high-water mark")
}

func measure(w *workload, count, size int) (observation, error) {
	row := observation{Ops: count}
	spans := make([]int64, count)
	var initial, final runtime.MemStats
	before := sample()
	runtime.ReadMemStats(&initial)
	begin := time.Now()
	for i := range count {
		t := time.Now()
		v, err := w.step(i, size)
		spans[i] = time.Since(t).Nanoseconds()
		if err != nil {
			return row, err
		}
		row.Digest = row.Digest*31 + uint64(v)
	}
	row.Ns = time.Since(begin).Nanoseconds()
	runtime.ReadMemStats(&final)
	after := sample()
	row.Bytes = final.TotalAlloc - initial.TotalAlloc
	row.Objects = final.Mallocs - initial.Mallocs
	row.AutoGC = after.cycles - before.cycles
	row.GCNs = int64((after.gcSeconds - before.gcSeconds) * 1e9)
	row.AssistNs = int64((after.assistSeconds - before.assistSeconds) * 1e9)
	slices.Sort(spans)
	row.P50Ns = spans[(count*50-1)/100]
	row.P99Ns = spans[(count*99-1)/100]

	// Keep the workload reachable through a separate retention checkpoint.
	checkpoint := time.Now()
	runtime.GC()
	row.CheckpointNs = time.Since(checkpoint).Nanoseconds()
	settled := sample()
	row.Live, row.Scan = settled.live, settled.scan
	row.External = w.storage.external()
	runtime.KeepAlive(w)
	rss, err := highWater()
	if err != nil {
		return row, err
	}
	row.RSS = rss
	peak, err := cgroup("memory.peak")
	if err != nil {
		return row, err
	}
	row.Cgroup, err = strconv.ParseInt(peak, 10, 64)
	return row, err
}

type trial struct {
	Go          string
	Procs       int
	Limit, GOGC uint64
	Cgroup      map[string]string
	InitNs      int64
	Samples     []observation
	ClosedBytes int
}

func experiment(w *workload) (result trial, err error) {
	result.Go = runtime.Version()
	result.Procs = runtime.GOMAXPROCS(0)
	settings := []metrics.Sample{{Name: "/gc/gomemlimit:bytes"}, {Name: "/gc/gogc:percent"}}
	metrics.Read(settings)
	result.Limit, result.GOGC = settings[0].Value.Uint64(), settings[1].Value.Uint64()
	result.Cgroup = map[string]string{}
	started := time.Now()
	if err = w.init(); err != nil {
		return result, err
	}
	result.InitNs = time.Since(started).Nanoseconds()
	defer func() {
		err = errors.Join(err, w.storage.close())
		result.ClosedBytes = w.storage.external()
	}()
	for _, phase := range [][2]int{{32, 8192}, {1024, 8192}, {128, 131072}, {128, 8192}} {
		row, e := measure(w, phase[0], phase[1])
		if e != nil {
			return result, e
		}
		result.Samples = append(result.Samples, row)
	}
	for _, key := range []string{"memory.max", "memory.swap.max", "memory.events", "cpu.max", "cpuset.cpus.effective"} {
		text, e := cgroup(key)
		if e != nil {
			return result, e
		}
		result.Cgroup[key] = text
	}
	return result, nil
}

func run() error {
	if len(os.Args) != 3 || (os.Args[2] != "A" && os.Args[2] != "B") {
		return errors.New("expected workload ID and A or B")
	}
	result, err := experiment(&workload{id: os.Args[1], candidate: os.Args[2] == "B"})
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func main() {
	if err := run(); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
