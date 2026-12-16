// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package tables

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type phase struct {
	Ops, Ns, P50Ns, P99Ns, Bytes, Objects, AutoGC, GCNs, AssistNs, Live, Scan, RSS, Cgroup, CheckpointNs float64
}

type round struct {
	Micro        map[string]string
	Measurements map[string]map[string]struct{ Samples []phase }
}

type stats struct {
	p50, p99, rate, size, objects, cycles, cpu, assist, live, scan, cold, burst, recovery, rss, cgroup, checkpoint series
}

func (s *stats) observe(phases []phase) {
	a, b, c, d := phases[0], phases[1], phases[2], phases[3]
	s.p50 = append(s.p50, b.P50Ns/1000)
	s.p99 = append(s.p99, b.P99Ns/1000)
	s.rate = append(s.rate, b.Ops*1e6/b.Ns)
	s.size = append(s.size, b.Bytes/b.Ops)
	s.objects = append(s.objects, b.Objects/b.Ops)
	s.cycles = append(s.cycles, b.AutoGC)
	s.cpu = append(s.cpu, b.GCNs/1e6)
	s.assist = append(s.assist, b.AssistNs/1e6)
	s.live = append(s.live, b.Live/mib)
	s.scan = append(s.scan, b.Scan/mib)
	s.cold = append(s.cold, a.Live/mib)
	s.burst = append(s.burst, c.Live/mib)
	s.recovery = append(s.recovery, d.Live/mib)
	s.rss = append(s.rss, d.RSS/mib)
	s.cgroup = append(s.cgroup, d.Cgroup/mib)
	s.checkpoint = append(s.checkpoint, b.CheckpointNs/1000)
}

func pair(a, b series, digits int) string {
	if digits < 0 {
		return neat(a.median()) + " / " + neat(b.median())
	}
	return fmt.Sprintf("%.*f / %.*f", digits, a.median(), digits, b.median())
}

func compare(version string, tables []table, outputs map[string][]byte) error {
	var study struct{ Pairs []round }
	if err := project("evidence/repeat/"+version+".json", &study); err != nil {
		return err
	}
	if len(study.Pairs) != 10 {
		return errors.New("expected ten paired trials")
	}
	var worst, peak float64
	var checkpoint string
	for _, id := range []string{"B17", "B18", "B19", "B20", "B21", "B22"} {
		var a, b stats
		for _, r := range study.Pairs {
			for side, acc := range map[string]*stats{"A": &a, "B": &b} {
				phases := r.Measurements[id][side].Samples
				if len(phases) != 4 || phases[1].Ops != 1024 || phases[1].Ns <= 0 {
					return fmt.Errorf("incomplete %s/%s", id, side)
				}
				acc.observe(phases)
				for _, p := range phases {
					worst = max(worst, p.P99Ns)
					peak = max(peak, p.Cgroup)
				}
			}
		}
		label := version + " " + id
		tables[0].add(label, pair(a.p50, b.p50, 2), pair(a.p99, b.p99, 2), pair(a.rate, b.rate, 0), pair(a.size, b.size, 0), pair(a.objects, b.objects, 2))
		tables[1].add(label, pair(a.cycles, b.cycles, -1), pair(a.cpu, b.cpu, 3), pair(a.assist, b.assist, 3), pair(a.live, b.live, 2), pair(a.scan, b.scan, 2))
		tables[2].add(label, pair(a.cold, b.cold, 2), pair(a.burst, b.burst, 2), pair(a.recovery, b.recovery, 2), pair(a.rss, b.rss, 2), pair(a.cgroup, b.cgroup, 2))
		if id == "B18" {
			checkpoint = pair(a.checkpoint, b.checkpoint, 0)
		}
	}
	tables[4].add(version, checkpoint, fmt.Sprintf("%.3f", worst/1e6), fmt.Sprintf("%.2f", peak/mib))
	return micro(version, study.Pairs, &tables[3], outputs)
}

func micro(version string, rounds []round, t *table, outputs map[string][]byte) error {
	for _, side := range []string{"A", "B"} {
		var logs []string
		for _, r := range rounds {
			logs = append(logs, r.Micro[side])
		}
		outputs["build/benchstat/"+version+"-"+side+".txt"] = []byte(strings.Join(logs, "\n") + "\n")
		for _, id := range []string{"B17", "B19"} {
			var timings, sizes, objects series
			for _, log := range logs {
				row, err := benchmark(log, id)
				if err != nil {
					return err
				}
				timings = append(timings, row[0])
				sizes = append(sizes, row[1])
				objects = append(objects, row[2])
			}
			low, high := slices.Min(timings), slices.Max(timings)
			t.add(version+" "+id, side, fmt.Sprintf("%.2f", timings.median()), fmt.Sprintf("%.1f–%.1f", low, high), neat(sizes.median()), neat(objects.median()))
		}
	}
	return nil
}

func benchmark(log, id string) ([3]float64, error) {
	var result [3]float64
	found := false
	for line := range strings.SplitSeq(log, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "BenchmarkWork/"+id+"-2" {
			continue
		}
		if found || len(fields) != 8 || fields[3] != "ns/op" || fields[5] != "B/op" || fields[7] != "allocs/op" {
			return result, fmt.Errorf("invalid benchmark %s", id)
		}
		n, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil || n == 0 {
			return result, errors.New("missing benchmark iterations")
		}
		found = true
		for i := range result {
			value, parseErr := strconv.ParseFloat(fields[2*i+2], 64)
			if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || (i == 0 && value == 0) {
				return result, fmt.Errorf("invalid benchmark value in %s", line)
			}
			result[i] = value
		}
	}
	if !found {
		return result, fmt.Errorf("missing benchmark %s", id)
	}
	return result, nil
}
