// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package tables

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type window struct {
	DurationNs, Operations, AllocatedBytes, GCCycles, GCCPUSeconds, LiveBytes, PeakRSSBytes, PeakCgroupBytes float64
	LatencyNs                                                                                                [][2]int64
}

type run struct {
	Trial struct{ Phases map[string]window }
}

type measures struct {
	size, latency, rate, cycles, cpu series
}

// The three service phases each contain exactly 4,096 requests. Find the
// inclusive bucket that first reaches ceil(0.99*4096), retaining its upper
// bound instead of interpolating latency between buckets.
func (w window) bound() (float64, error) {
	if w.Operations != 4096 || w.DurationNs <= 0 {
		return 0, errors.New("unexpected timed phase")
	}
	var seen int64
	upper := int64(-1)
	var bound float64
	for _, bucket := range w.LatencyNs {
		if bucket[0] <= upper || bucket[1] < 1 || bucket[1] > 4096-seen {
			return 0, errors.New("invalid histogram")
		}
		upper = bucket[0]
		if seen < 4056 && seen+bucket[1] >= 4056 {
			bound = float64(upper)
		}
		seen += bucket[1]
	}
	if seen != 4096 {
		return 0, errors.New("incomplete histogram")
	}
	return bound, nil
}

func continuous(version string, tables []table) error {
	var data struct{ Runs []run }
	if err := project("evidence/continuous/"+version+".json", &data); err != nil {
		return err
	}
	if len(data.Runs) != 10 {
		return errors.New("expected ten service runs")
	}
	var high, rss, charge float64
	low := math.MaxFloat64
	for _, name := range []string{"steady", "burst", "recovery"} {
		var m measures
		for _, trial := range data.Runs {
			p := trial.Trial.Phases[name]
			ns, err := p.bound()
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			rate := p.Operations * 1e9 / p.DurationNs
			high = max(high, ns)
			low = min(low, rate)
			m.size = append(m.size, p.AllocatedBytes/p.Operations)
			m.latency = append(m.latency, ns/1000)
			m.rate = append(m.rate, rate)
			m.cycles = append(m.cycles, p.GCCycles)
			m.cpu = append(m.cpu, p.GCCPUSeconds*1000)
		}
		label := strings.ToUpper(name[:1]) + name[1:]
		tables[1].add(version, label, grouped(m.size.median(), 1), fmt.Sprintf("%.3f", m.latency.median()), grouped(m.rate.median(), 0), neat(m.cycles.median()), fmt.Sprintf("%.3f", m.cpu.median()))
	}
	var drain, same, fallRSS, fallCharge int
	for _, trial := range data.Runs {
		phases := trial.Trial.Phases
		if phases["drain"].GCCycles > 0 {
			drain++
		}
		if phases["drain"].LiveBytes == phases["recovery"].LiveBytes {
			same++
		}
		var prior window
		var lowerRSS, lowerCharge bool
		for _, name := range []string{"startup", "steady", "burst", "recovery", "drain"} {
			p := phases[name]
			if p.PeakRSSBytes <= 0 || p.PeakCgroupBytes <= 0 {
				return errors.New("missing service peak")
			}
			rss = max(rss, p.PeakRSSBytes)
			charge = max(charge, p.PeakCgroupBytes)
			lowerRSS = lowerRSS || p.PeakRSSBytes < prior.PeakRSSBytes
			lowerCharge = lowerCharge || p.PeakCgroupBytes < prior.PeakCgroupBytes
			prior = p
		}
		if lowerRSS {
			fallRSS++
		}
		if lowerCharge {
			fallCharge++
		}
	}
	tables[0].add(version, fmt.Sprintf("%.6f", high/1e6), grouped(low, 0), fmt.Sprintf("%.3f", rss/mib), fmt.Sprintf("%.3f", charge/mib))
	tables[2].add(version, strconv.Itoa(drain), strconv.Itoa(same), strconv.Itoa(fallRSS), strconv.Itoa(fallCharge))
	return nil
}
