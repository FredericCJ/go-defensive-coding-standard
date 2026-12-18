// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package memory

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/assessment"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

// SHA-256 of the published five phases, each followed by its frame bytes.
const inputDigest = "8b0494c4fd207e9ec4aa3be2e48fc51605767868efe49d5c140e90045eecc1bb"

type experiment struct {
	environment
	Sampling  string   `json:"sampling"`
	Exclusive bool     `json:"exclusive"`
	Runs      []launch `json:"runs"`
}
type launch struct {
	Go       string            `json:"go"`
	Procs    int               `json:"procs"`
	GC       string            `json:"gc"`
	Limit    string            `json:"limit"`
	Cgroup   map[string]string `json:"cgroup"`
	Raw      map[string]any    `json:"phases,omitempty"`
	Finished time.Time         `json:"finished"`
	Binary   string            `json:"binary"`
	Trial    trial             `json:"trial"`
	Digest   string            `json:"digest,omitempty"`
}
type trial struct {
	ID      string         `json:"id"`
	Job     string         `json:"job"`
	Started time.Time      `json:"started"`
	Input   string         `json:"input"`
	Ledger  map[string]any `json:"ledger"`
	Phases  map[string]any `json:"phases"`
}

func (l launch) digest() (string, error) {
	l.Digest = ""
	data, err := json.Marshal(l)
	if err != nil {
		return "", err
	}
	return host.Sum(data), nil
}

const sampling = "phase boundaries through worker close"

func (r *runner) service(ctx context.Context, count int) (e experiment, err error) {
	root, err := os.OpenRoot(r.dir)
	if err != nil {
		return e, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	e.Sampling = sampling
	for i := range count {
		var id [16]byte
		if _, err = rand.Read(id[:]); err != nil {
			return e, err
		}
		name := fmt.Sprintf("cid-%d", i)
		start := time.Now().UTC()
		data, runErr := r.launch(ctx, []string{"--cidfile=" + filepath.Join(r.dir, name), "-e", "GOMEMLIMIT=160MiB"}, []string{"/app/worker"})
		if runErr != nil {
			return e, runErr
		}
		var l launch
		if err = contract.Decode(data, &l); err != nil {
			return e, err
		}
		job, readErr := root.ReadFile(name)
		if readErr != nil {
			return e, readErr
		}
		l.Binary = r.Binaries["worker"]
		l.Finished = time.Now().UTC()
		l.Trial = trial{ID: fmt.Sprintf("%x", id), Job: strings.TrimSpace(string(job)), Input: inputDigest, Started: start, Ledger: map[string]any{}, Phases: l.Raw}
		l.Raw = nil
		if l.Digest, err = l.digest(); err != nil {
			return e, err
		}
		e.Runs = append(e.Runs, l)
	}
	r.Finished = time.Now().UTC()
	e.environment = r.environment
	return e, e.validate(r.Version, count)
}

func (e experiment) validate(version string, count int) error {
	if err := e.verify("continuous", version); err != nil {
		return err
	}
	if e.Exclusive || e.Sampling != sampling || len(e.Runs) != count {
		return errors.New("unexpected service protocol")
	}
	ids, jobs := map[string]bool{}, map[string]bool{}
	for _, l := range e.Runs {
		digest, err := l.digest()
		if err != nil || digest != l.Digest {
			return errors.New("invalid run digest")
		}
		t := l.Trial
		if l.Raw != nil || l.Binary != e.Binaries["worker"] || t.Input != inputDigest || t.Ledger == nil || len(t.Ledger) > 0 {
			return errors.New("mismatched service context")
		}
		if !digestOK(t.Job) || jobs[t.Job] {
			return errors.New("invalid or reused container")
		}
		if len(t.ID) != 32 || !digestOK(t.ID+t.ID) || ids[t.ID] {
			return errors.New("invalid or repeated ID")
		}
		ids[t.ID], jobs[t.Job] = true, true
		if t.Started.Before(e.Started) || !t.Started.Before(l.Finished) || l.Finished.After(e.Finished) || l.Go != "go"+version || l.Procs != 2 || l.GC != "100" || l.Limit != "160MiB" {
			return errors.New("wrong launch timing or runtime")
		}
		if err = e.container(l.Cgroup); err != nil {
			return err
		}
		if err = checkService(t.Phases); err != nil {
			return err
		}
	}
	return nil
}
func checkService(phases map[string]any) error {
	m, err := assessment.Measure(phases, 4096)
	if err != nil {
		return err
	}
	if m["failedOps"] != 0 || m["peakExternalBytes"] != 0 || m["gcCycles"] < 1 || m["liveBytes"] < 1 {
		return errors.New("incomplete GC or response accounting")
	}
	if m["p99Ns"] > 25_000_000 || m["minOpsPerSecond"] < 500 || max(m["peakCgroupBytes"], m["peakRSSBytes"]) > 224*mib {
		return errors.New("service outside budget")
	}
	var previous int64
	for i, name := range []string{"startup", "steady", "burst", "recovery", "drain"} {
		ops := []int64{32, 4096, 4096, 4096, 32}[i]
		size := int64(4096)
		if name == "burst" {
			size = 32768
		}
		phase, ok := phases[name].(map[string]any)
		if !ok {
			return fmt.Errorf("missing phase %s", name)
		}
		metric := func(key string) int64 {
			n, valid := phase[key].(json.Number)
			if !valid {
				return -1
			}
			v, numErr := n.Int64()
			if numErr != nil {
				return -1
			}
			return v
		}
		if metric("operations") != ops || metric("allocations") < ops || metric("allocatedBytes") < ops*size || metric("runtimeBytes") < 1 || metric("scannableBytes") < 1 || metric("peakCgroupBytes") < previous {
			return fmt.Errorf("invalid %s accounting", name)
		}
		previous = metric("peakCgroupBytes")
	}
	return nil
}

// Recompute the internal digest after deliberate semantic changes so that
// structural integrity alone cannot satisfy the rejection test.
func (e experiment) corrupt(version string) error {
	if len(e.Runs) < 2 {
		return errors.New("missing controls")
	}
	original, err := json.Marshal(e)
	if err != nil {
		return err
	}
	for _, name := range []string{"job", "id", "binary", "peak", "tail", "rate", "phase", "tamper"} {
		var copyOf experiment
		if err = contract.Decode(original, &copyOf); err != nil {
			return err
		}
		row := &copyOf.Runs[1]
		phases := row.Trial.Phases
		burst, ok := phases["burst"].(map[string]any)
		if !ok {
			return errors.New("no burst phase")
		}
		switch name {
		case "job":
			row.Trial.Job = e.Runs[0].Trial.Job
		case "id":
			row.Trial.ID = e.Runs[0].Trial.ID
		case "binary":
			row.Binary = strings.Repeat("0", 64)
		case "peak":
			burst["peakRSSBytes"] = json.Number("0")
		case "tail":
			burst["latencyNs"] = []any{[]any{json.Number("33554432"), json.Number("4096")}}
			burst["durationNs"] = json.Number("6000000000")
		case "rate":
			burst["durationNs"] = json.Number("10000000000")
		case "phase":
			delete(phases, "recovery")
		case "tamper":
			burst["durationNs"] = json.Number("500000000")
		default:
			return errors.New("unknown control")
		}
		if name != "tamper" {
			if row.Digest, err = row.digest(); err != nil {
				return err
			}
		}
		if err = copyOf.validate(version, rounds); err == nil {
			return fmt.Errorf("accepted %s mutation", name)
		}
	}
	return nil
}
