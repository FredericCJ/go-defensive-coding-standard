// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package campaign records isolated Go fuzz runs for the B35 study.
package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/adopt"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

type target struct {
	Package string `json:"package"`
	Name    string `json:"name"`
}

func targets() []target {
	return []target{
		{"lessons", "Arithmetic"}, {"lessons", "Equality"}, {"lessons", "Framing"}, {"lessons", "Decoding"},
		{"lessons", "ShortIO"}, {"lessons", "Ownership"}, {"lessons", "Cancellation"}, {"lessons", "Replay"},
		{"contract", "Evidence"}, {"assessment", "Review"}, {"assessment", "Workload"}, {"assessment", "Release"},
	}
}

type observation struct {
	Target     target    `json:"target"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Executions uint64    `json:"executions"`
	Last       string    `json:"last"`
	Status     string    `json:"status"`
}

type data struct {
	Compiler string            `json:"compiler"`
	CPUs     string            `json:"cpu_set,omitempty"`
	Budget   string            `json:"budget"`
	Workers  int               `json:"workers"`
	Source   map[string]string `json:"sources"`
	Results  []observation     `json:"results"`
}

func measure(ctx context.Context, t target, budget string) (observation, error) {
	ctx, cancel := context.WithTimeout(ctx, 9*time.Minute)
	defer cancel()
	row := observation{Target: t, Start: time.Now().UTC(), Status: "incomplete"}
	cmd := exec.CommandContext(ctx, "go", "test", "-mod=vendor", "-count=1", "-run=^$", "-timeout=8m", "-parallel=2")
	cmd.Args = append(cmd.Args, "-fuzz=^FuzzRC2"+t.Name+"$", "-fuzztime="+budget, "./internal/"+t.Package)
	cmd.WaitDelay = 3 * time.Second
	log, err := cmd.CombinedOutput()
	row.End = time.Now().UTC()
	if writeErr := host.Write("logs/"+t.Name+".txt", log); writeErr != nil {
		return row, errors.Join(err, writeErr)
	}
	if err != nil {
		return row, fmt.Errorf("%s: %w", t.Name, err)
	}
	for line := range bytes.Lines(log) {
		if bytes.HasPrefix(line, []byte("fuzz: elapsed: ")) && bytes.Contains(line, []byte(", execs: ")) {
			row.Last = strings.TrimSpace(string(line))
		}
	}
	row.Executions, err = count(row.Last)
	if err != nil || !bytes.Contains(log, []byte("fuzzing with 2 workers")) || !bytes.Contains(log, []byte("\nPASS\n")) {
		return row, fmt.Errorf("missing fuzz evidence for %s", t.Name)
	}
	row.Status = "passed"
	return row, nil
}

func count(line string) (uint64, error) {
	groups := regexp.MustCompile(`^fuzz: elapsed: [^,]+, execs: ([0-9]+) `).FindStringSubmatch(line)
	if len(groups) != 2 {
		return 0, errors.New("missing final execution count")
	}
	return strconv.ParseUint(groups[1], 10, 64)
}

func duration(release bool) string {
	if release {
		return "5m"
	}
	return "1000x"
}

// Inside executes only on the disposable volume. Keep every attempt,
// including Go's minimized inputs, even if an adjacent worker fails.
func Inside(ctx context.Context, release bool) error {
	if os.Getenv("GDCS_CAMPAIGN") != "isolated" {
		return errors.New("use gdcsdev fuzz VERSION")
	}
	compiler, err := host.Capture(ctx, "go", "env", "GOVERSION")
	if err != nil {
		return err
	}
	set := targets()
	r := data{Compiler: strings.TrimPrefix(strings.TrimSpace(string(compiler)), "go"), Budget: duration(release), Workers: 2, Results: make([]observation, len(set))}
	// Warm the shared build cache once and replay all retained seeds first.
	if _, err = host.Capture(ctx, "go", "test", "-count=1", "-mod=vendor", "-run=^FuzzRC2", "./internal/assessment", "./internal/contract", "./internal/lessons"); err != nil {
		return err
	}
	// Compile the instrumented packages serially before the timed workers
	// start. An unsuccessful build is not an input-triggered failure.
	for _, pkg := range []string{"lessons", "contract", "assessment"} {
		if _, err = host.Capture(ctx, "go", "test", "-mod=vendor", "-c", "-fuzz=^FuzzRC2", "-o", "/dev/null", "./internal/"+pkg); err != nil {
			return err
		}
	}
	var wg sync.WaitGroup
	failures := make([]error, len(set))
	slots := make(chan struct{}, 2)
	if release {
		slots = make(chan struct{}, len(set))
	}
	for i, t := range set {
		wg.Go(func() {
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				failures[i] = ctx.Err()
				return
			}
			defer func() { <-slots }()
			r.Results[i], failures[i] = measure(ctx, t, r.Budget)
			if e := save("logs/"+t.Name+".json", r.Results[i]); e != nil {
				failures[i] = errors.Join(failures[i], e)
			}
		})
	}
	wg.Wait()
	return errors.Join(save("results.json", r), errors.Join(failures...))
}

func save(file string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return host.Write(file, append(raw, '\n'))
}

func inputs(ctx context.Context, dir string) (map[string]string, error) {
	list, err := host.Capture(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "go.mod", "go.sum", "internal/campaign/fuzz.go", "internal/assessment", "internal/lessons", "internal/checkio", "internal/security", "internal/contract", "docs/directives.json", "docs/evidence.schema.json", "docs/project.schema.json", "docs/project.example.json", "Dockerfile")
	if err != nil {
		return nil, err
	}
	source := map[string]string{}
	for _, name := range strings.Split(strings.TrimSuffix(string(list), "\x00"), "\x00") {
		raw, readErr := host.Read(name)
		if readErr != nil {
			return nil, readErr
		}
		source[name] = host.Sum(raw)
		if dir != "" {
			if err = host.Write(filepath.Join(dir, name), raw); err != nil {
				return nil, err
			}
		}
	}
	return source, nil
}

func (r data) validate(ctx context.Context, compiler string, release bool) error {
	names := targets()
	if r.Compiler != compiler || r.Workers != 2 || r.Budget != duration(release) || len(r.Results) != len(names) {
		return errors.New("unexpected B35 run")
	}
	for i, row := range r.Results {
		n, err := count(row.Last)
		if err != nil || n == 0 || n != row.Executions || row.Target != names[i] || row.Status != "passed" || !row.End.After(row.Start) || release && row.End.Sub(row.Start) < 5*time.Minute || !release && n < 1000 {
			return fmt.Errorf("invalid B35 record %s on %s", names[i].Name, compiler)
		}
	}
	sums, err := inputs(ctx, "")
	if err != nil {
		return err
	}
	if !maps.Equal(r.Source, sums) {
		return errors.New("B35 sources changed")
	}
	return nil
}

func read(file string) (data, error) {
	var r data
	raw, err := host.Read(file)
	if err != nil {
		return r, err
	}
	err = contract.Decode(raw, &r)
	return r, err
}

// Verify reconciles both release captures with the source and expected budget.
func Verify(ctx context.Context) error {
	for _, v := range []string{"1.26.12", "1.27.5"} {
		r, err := read("evidence/fuzz-" + v + ".json")
		if err != nil {
			return err
		}
		if err = r.validate(ctx, v, true); err != nil {
			return err
		}
	}
	return nil
}

// Run stages only the tested packages and pinned dependencies. The container
// receives no network, host module cache, Git metadata or signing credentials.
func Run(ctx context.Context, version string, release bool) error {
	image, err := adopt.Image(ctx, "build/kit", version)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("build", "campaign-"+version+"-")
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintln(os.Stderr, "B35 working directory", dir); err != nil {
		return err
	}
	source, err := inputs(ctx, dir)
	if err != nil {
		return err
	}
	if _, err = host.Capture(ctx, "go", "mod", "verify"); err != nil {
		return err
	}
	if _, err = host.Capture(ctx, "go", "mod", "vendor", "-o", dir+"/vendor"); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	work, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if strings.ContainsAny(work+exe, ":\r\n,") || os.Getuid() == 0 {
		return errors.New("run B35 unprivileged from a local path")
	}
	ctx, cancel := context.WithTimeout(ctx, 16*time.Minute)
	defer cancel()
	cmd := adopt.Command(ctx)
	limit := "4"
	if release {
		limit = "9"
	}
	cpus := os.Getenv("GDCS_CPUSET")
	if cpus != "" {
		cmd.Args = append(cmd.Args, "--cpuset-cpus="+cpus)
	}
	cmd.Args = append(cmd.Args, "--network=none", "--cpus="+limit, "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "-v", exe+":/driver:ro", "-v", work+":/work", "-w", "/work", "-e", "GOMAXPROCS=2", "-e", "GOPROXY=off", "-e", "GDCS_CAMPAIGN=isolated", "-e", "GDCS_HOME=/work", image, "/driver", "inside-fuzz")
	if release {
		cmd.Args = append(cmd.Args, "--release")
	}
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("see %s/logs: %w", dir, err)
	}
	r, err := read(dir + "/results.json")
	if err != nil {
		return err
	}
	r.Source = source
	r.CPUs = cpus
	if err = r.validate(ctx, version, release); err != nil {
		return err
	}
	folder := "build"
	if release {
		folder = "evidence"
	}
	return save(folder+"/fuzz-"+version+".json", r)
}
