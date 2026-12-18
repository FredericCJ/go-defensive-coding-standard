// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package memory

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
)

type observation struct {
	Ops                                                                                                       int
	Digest                                                                                                    uint64 `json:",string"`
	Ns, P50Ns, P99Ns, Bytes, Objects, AutoGC, GCNs, AssistNs, CheckpointNs, Live, Scan, External, RSS, Cgroup int64
}
type sample struct {
	Go                                      string
	Procs, Limit, GOGC, InitNs, ClosedBytes int64
	Cgroup                                  map[string]string
	Samples                                 []observation
}
type pair struct {
	Order        string                       `json:"order"`
	Micro        map[string]string            `json:"micro"`
	Measurements map[string]map[string]sample `json:"measurements"`
}
type comparison struct {
	environment
	Pairs []pair `json:"pairs"`
}

func cases() []string { return []string{"B17", "B18", "B19", "B20", "B21", "B22"} }
func limits() map[string]int64 {
	return map[string]int64{"B17": 2, "B18": 6, "B19": 2, "B20": 18, "B21": 22, "B22": 10}
}
func order(i int) string {
	if i%2 == 0 {
		return "AB"
	}
	return "BA"
}
func limit(work, variant string) int64 {
	if work == "B21" && variant == "B" {
		return 32
	}
	return 160
}

func (r *runner) paired(ctx context.Context, count int) (comparison, error) {
	var c comparison
	for i := range count {
		p := pair{Order: order(i), Micro: map[string]string{}, Measurements: map[string]map[string]sample{}}
		for _, id := range append(cases(), "micro") {
			if id != "micro" {
				p.Measurements[id] = make(map[string]sample)
			}
			for _, v := range strings.Split(p.Order, "") {
				opts := []string{"-e", fmt.Sprintf("GOMEMLIMIT=%dMiB", limit(id, v)), "-e", "VARIANT=" + v}
				args := []string{"/app/worker", id, v}
				if id == "micro" {
					args = []string{"/app/micro", "-test.run=^$", "-test.bench=^BenchmarkWork", "-test.benchmem", "-test.benchtime=100ms"}
				}
				data, err := r.launch(ctx, opts, args)
				if err != nil {
					return c, fmt.Errorf("%s/%s: %w", id, v, err)
				}
				if id == "micro" {
					p.Micro[v] = strings.TrimSpace(string(data))
					continue
				}
				var row sample
				if err = contract.Decode(data, &row); err != nil {
					return c, err
				}
				p.Measurements[id][v] = row
			}
		}
		c.Pairs = append(c.Pairs, p)
	}
	r.Finished = time.Now().UTC()
	c.environment = r.environment
	_, err := c.validate(r.Version, count)
	return c, err
}

func (c comparison) validate(version string, count int) (map[string][]uint64, error) {
	if err := c.verify("testdata", version); err != nil {
		return nil, err
	}
	if len(c.Pairs) != count {
		return nil, errors.New("missing comparison rounds")
	}
	expected := map[string][]uint64{}
	for i, p := range c.Pairs {
		if p.Order != order(i) || len(p.Measurements) != 6 || len(p.Micro) != 2 {
			return nil, errors.New("unbalanced comparison")
		}
		for _, v := range strings.Split(p.Order, "") {
			log := p.Micro[v]
			for _, id := range []string{"B17", "B19"} {
				if !strings.Contains(log, "BenchmarkWork/"+id+"-2") || !strings.Contains(log, "allocs/op") || !strings.HasSuffix(log, "PASS") {
					return nil, errors.New("missing comparison benchmark")
				}
			}
			for _, id := range cases() {
				row := p.Measurements[id][v]
				if len(p.Measurements[id]) != 2 || row.Go != "go"+version || row.GOGC != 100 || row.Procs != 2 || row.Limit != limit(id, v)*mib || row.ClosedBytes != 0 || row.InitNs < 1 || len(row.Samples) != 4 {
					return nil, fmt.Errorf("%s/%s incomplete worker", id, v)
				}
				if err := c.container(row.Cgroup); err != nil {
					return nil, err
				}
				var result []uint64
				for j, ops := range []int{32, 1024, 128, 128} {
					s := row.Samples[j]
					if err := s.check(id, v, ops); err != nil {
						return nil, fmt.Errorf("%s/%s round %d phase %d: %w", id, v, i, j, err)
					}
					result = append(result, s.Digest)
				}
				if prev, ok := expected[id]; ok && !reflect.DeepEqual(result, prev) {
					return nil, fmt.Errorf("%s output mismatch", id)
				}
				expected[id] = result
			}
		}
	}
	return expected, nil
}
func (s observation) check(id, v string, ops int) error {
	external := int64(0)
	if id == "B22" && v == "B" {
		external = 8 * mib
	}
	if s.Ops != ops || s.P50Ns < 1 || s.P50Ns > s.P99Ns || s.P99Ns > s.Ns || s.P99Ns > 25_000_000 || s.Ns > int64(ops)*2_000_000 {
		return errors.New("timing or stall limit")
	}
	if s.CheckpointNs < 1 || s.External != external || s.Live < 1 || s.Live > limits()[id]*mib || s.Scan < 1 || s.RSS < 1 || s.Cgroup < 1 || max(s.Cgroup, s.RSS) > 224*mib || min(s.AutoGC, s.Objects, s.Bytes, s.GCNs, s.AssistNs) < 0 {
		return errors.New("invalid accounting or retention limit")
	}
	return nil
}

// Verify reconciles both compilers, all repetition pairs and service launches.
func Verify() error {
	var first map[string][]uint64
	for _, version := range []string{"1.26.12", "1.27.5"} {
		var c comparison
		if err := load("evidence/repeat/"+version+".json", &c); err != nil {
			return err
		}
		results, err := c.validate(version, rounds)
		if err != nil {
			return err
		}
		if first != nil && !reflect.DeepEqual(first, results) {
			return errors.New("different workload outputs across compilers")
		}
		first = results
		var s experiment
		if err = load("evidence/continuous/"+version+".json", &s); err != nil {
			return err
		}
		if err = s.validate(version, rounds); err != nil {
			return err
		}
		if err = s.corrupt(version); err != nil {
			return err
		}
	}
	return nil
}
