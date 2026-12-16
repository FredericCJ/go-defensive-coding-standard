// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package memory runs isolated allocation and service workloads and validates
// the observations against the recorded Linux reference protocol.
package memory

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

const (
	mib    = 1 << 20
	rounds = 10
	driver = "tests/memory/"
)

func image(version string) string {
	switch version {
	case "1.26.12":
		return "golang:1.26.12-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9"
	case "1.27.5":
		return "golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c"
	default:
		return ""
	}
}

type environment struct {
	Owner    string            `json:"SPDX-FileCopyrightText"`
	License  string            `json:"SPDX-License-Identifier"`
	Version  string            `json:"version"`
	Image    string            `json:"image"`
	Target   string            `json:"target"`
	CPU      string            `json:"cpu"`
	CPUs     string            `json:"cpus"`
	Kernel   string            `json:"kernel"`
	Docker   string            `json:"docker"`
	Source   map[string]string `json:"source"`
	Binaries map[string]string `json:"binaries"`
	Tests    string            `json:"tests"`
	Started  time.Time         `json:"started"`
	Finished time.Time         `json:"finished"`
}
type runner struct {
	environment
	dir, src, exe string
}

func cpuSet() (string, error) {
	raw := os.Getenv("GDCS_MEMORY_CPUS")
	if raw == "" {
		status, err := os.ReadFile("/proc/self/status")
		if err != nil {
			return "", err
		}
		_, list, ok := strings.Cut(string(status), "Cpus_allowed_list:")
		if !ok {
			return "", errors.New("no CPU affinity")
		}
		cpu, _, _ := strings.Cut(strings.TrimSpace(list), "\n")
		var choices []string
		for _, interval := range strings.Split(cpu, ",") {
			a, b, hasEnd := strings.Cut(interval, "-")
			start, parseErr := strconv.ParseInt(a, 10, 32)
			if parseErr != nil {
				return "", parseErr
			}
			choices = append(choices, a)
			if hasEnd && a != b {
				choices = append(choices, strconv.FormatInt(start+1, 10))
			}
			if len(choices) >= 2 {
				break
			}
		}
		if len(choices) < 2 {
			return "", errors.New("need two CPUs")
		}
		raw = strings.Join(choices[:2], ",")
	}
	a, b, _ := strings.Cut(raw, ",")
	left, e1 := strconv.ParseUint(a, 10, 32)
	right, e2 := strconv.ParseUint(b, 10, 32)
	if e1 != nil || e2 != nil || left >= right {
		return "", errors.New("set GDCS_MEMORY_CPUS to two ascending CPU indices")
	}
	if left+1 == right {
		return fmt.Sprintf("%d-%d", left, right), nil
	}
	return fmt.Sprintf("%d,%d", left, right), nil
}

func sources(sub string) (map[string]string, error) {
	sums := map[string]string{}
	for _, dir := range []string{driver + sub, "internal/memory", "internal/host", "internal/contract", "internal/assessment"} {
		files, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if f.Name() != "go.mod" && (!strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go")) {
				continue
			}
			path := filepath.Join(dir, f.Name())
			b, err := host.Read(path)
			if err != nil {
				return nil, err
			}
			sums[path] = host.Sum(b)
		}
	}
	return sums, nil
}

func (r *runner) prepare(ctx context.Context, sub, version string) error {
	r.Owner = "2026 FredericCJ"
	r.License = "MPL-2.0"
	r.Version = version
	r.Image = image(version)
	if r.Image == "" {
		return errors.New("unsupported Go version")
	}
	info, err := host.Capture(ctx, "docker", "info", "--format", "{{.CgroupVersion}} {{.ServerVersion}}")
	if err != nil {
		return err
	}
	if !strings.HasPrefix(string(info), "2 ") {
		return errors.New("requires cgroup v2")
	}
	r.Docker = strings.TrimSpace(string(info[2:]))
	r.Target = runtime.GOOS + "/" + runtime.GOARCH
	if r.Target != "linux/amd64" {
		return errors.New("requires Linux amd64")
	}
	ver, err := host.Capture(ctx, "uname", "-r")
	if err != nil {
		return err
	}
	r.Kernel = strings.TrimSpace(string(ver))
	cpu, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return err
	}
	for line := range strings.Lines(string(cpu)) {
		if strings.HasPrefix(line, "model name") {
			_, name, _ := strings.Cut(line, ":")
			r.CPU = strings.TrimSpace(name)
			break
		}
	}
	if r.CPUs, err = cpuSet(); err != nil {
		return err
	}
	if r.Source, err = sources(sub); err != nil {
		return err
	}
	r.Started = time.Now().UTC()
	r.src, err = filepath.Abs(driver + sub)
	if err != nil {
		return err
	}
	r.exe, err = os.Executable()
	if err != nil {
		return err
	}
	r.Binaries = make(map[string]string)
	return nil
}

func common() []string {
	return []string{"run", "--rm", "--read-only", "--network=none", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=128", "--platform=linux/amd64"}
}

// BuildWorker executes inside the pinned compiler image without network access.
func BuildWorker(ctx context.Context, sub string) error {
	if sub != "continuous" && sub != "testdata" {
		return errors.New("unknown workload")
	}
	files, err := host.Capture(ctx, "gofmt", "-l", ".")
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return fmt.Errorf("unformatted files: %s", files)
	}
	steps := [][]string{{"vet", "./..."}, {"test", "-race", "-count=1", "./..."}, {"build", "-trimpath", "-o", "/out/worker", "."}}
	if sub == "testdata" {
		steps = append(steps, []string{"test", "-c", "-trimpath", "-o", "/out/micro", "."})
	}
	for _, args := range steps {
		data, runErr := host.Capture(ctx, "go", args...)
		if runErr != nil {
			return fmt.Errorf("%w: %s", runErr, data)
		}
		if _, writeErr := os.Stdout.Write(data); writeErr != nil {
			return writeErr
		}
	}
	return nil
}
func (r *runner) build(ctx context.Context, sub string) (err error) {
	args := append(common(), "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "--tmpfs=/tmp:exec,size=2g", "-e", "HOME=/tmp", "-e", "GOMAXPROCS=4", "-e", "GOPROXY=off", "-e", "GOTOOLCHAIN=local", "-e", "GOWORK=off", "-v", r.src+":/src:ro", "-v", r.dir+":/out", "-v", r.exe+":/driver:ro", "-w", "/src", r.Image, "/driver", "worker", sub)
	log, err := host.Capture(ctx, "docker", args...)
	if err != nil {
		return err
	}
	r.Tests = strings.TrimSpace(string(log))
	names := []string{"worker"}
	if sub == "testdata" {
		names = append(names, "micro")
	}
	root, err := os.OpenRoot(r.dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	for _, name := range names {
		r.Binaries[name], err = host.FileSum(root, name)
		if err != nil {
			return err
		}
	}
	return nil
}
func (r *runner) launch(ctx context.Context, extra, command []string) ([]byte, error) {
	args := append(common(), "--user=10001:10001", "--cpuset-cpus="+r.CPUs, "--cpus=2", "--memory=256m", "--memory-swap=256m", "-e", "GOMAXPROCS=2", "-e", "GOGC=100", "-v", filepath.Join(r.dir, filepath.Base(command[0]))+":"+command[0]+":ro")
	args = append(args, extra...)
	args = append(args, r.Image)
	args = append(args, command...)
	return host.Capture(ctx, "docker", args...)
}

func (env environment) verify(sub, version string) error {
	sums, err := sources(sub)
	if err != nil {
		return err
	}
	if !maps.Equal(sums, env.Source) || env.Version != version || image(version) == "" || env.Image != image(version) || env.Target != "linux/amd64" || env.CPU == "" || env.CPUs == "" || env.Kernel == "" || env.Docker == "" || !strings.HasPrefix(env.Tests, "ok") || !env.Started.Before(env.Finished) {
		return errors.New("wrong study context, source or test result")
	}
	for _, name := range []string{"micro", "worker"} {
		if sub == "continuous" && name == "micro" {
			continue
		}
		if !digestOK(env.Binaries[name]) {
			return errors.New("missing worker digest")
		}
	}
	return nil
}
func digestOK(s string) bool { _, err := hex.DecodeString(s); return len(s) == 64 && err == nil }
func (env environment) container(cg map[string]string) error {
	if cg["cpuset.cpus.effective"] != env.CPUs || cg["cpu.max"] != "200000 100000" || cg["memory.max"] != "268435456" || cg["memory.swap.max"] != "0" {
		return errors.New("wrong cgroup limits")
	}
	for _, name := range []string{"max", "oom", "oom_kill"} {
		if !slices.Contains(strings.Split(cg["memory.events"], "\n"), name+" 0") {
			return fmt.Errorf("memory pressure: %s", name)
		}
	}
	return nil
}

// Collect launches fresh isolated workers, verifies their evidence and writes
// only a completed run. A smoke run never replaces a release record.
func Collect(ctx context.Context, sub, version string, release bool) (err error) {
	var r runner
	if sub != "continuous" && sub != "testdata" {
		return errors.New("invalid study")
	}
	if err = r.prepare(ctx, sub, version); err != nil {
		return err
	}
	r.dir, err = os.MkdirTemp("", "gdcs-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(r.dir)) }()
	if err = r.build(ctx, sub); err != nil {
		return err
	}
	count := 1
	dir := "build/"
	if release {
		count = rounds
		dir = "evidence/"
	}
	var record any
	if sub == "continuous" {
		record, err = r.service(ctx, count)
	} else {
		record, err = r.paired(ctx, count)
		sub = "repeat"
	}
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	return host.Write(dir+sub+"/"+version+".json", append(data, '\n'))
}

func load(name string, target any) error {
	data, err := host.Read(name)
	if err != nil {
		return err
	}
	return contract.Decode(data, target)
}
