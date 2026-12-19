// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package resilience runs B36-B42 and the separate population trial. These
// measurements are research records and cannot authorize an adopter claim.
package resilience

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/adopt"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

// PostgresImage pins the disposable database used by the study and the SBOM.
const PostgresImage = "postgres:18-alpine@sha256:8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5"
const fixtures = "internal/rc3study"
const population = "internal/closurestudy/population_test.go"

type record struct {
	Edition  string            `json:"edition"`
	Compiler string            `json:"compiler"`
	Database string            `json:"postgres_image"`
	Sources  map[string]string `json:"source_sha256"`
	Start    time.Time         `json:"started"`
	End      time.Time         `json:"finished"`
	Race     string            `json:"race_transcript"`
	Closure  string            `json:"closure_transcript"`
	SQL      string            `json:"postgres_transcript"`
}

func wantGo() []string {
	names := []string{
		"TestAtomicReceipts", "TestCancellationBorrow", "TestInitializationReadiness", "TestRevokedSnapshot",
		"TestSpoolRetention", "TestReloadAdmission", "TestLedgerResidual", "TestLeaseCycle",
		"TestCanonicalQuery", "TestStoredRendering", "TestDestinationPolicy", "TestLogBoundaries", "TestSpreadsheetExport",
		"TestRC3CommitUncertainty", "TestRC3RequestIdentity", "TestRC3ProviderReplay", "TestRC3CheckpointGap", "TestIPCWorkerRestart",
		"TestPartitionRights", "TestResumedWriter", "TestAvailabilityDenominator", "TestContinuityMatrix",
	}
	for _, scenario := range []string{
		"at-boundary", "different-plan", "different-subject", "different-deployment", "omitted-duty", "duplicate-duty",
		"server-denominator", "omitted-timeout", "repeated-terminal", "out-of-order", "stale-commit", "stale-ack",
		"too-late", "runner-reported-failure", "duplicate-debit", "fail-open", "zero-progress", "stale-and-incomplete",
		"progress-impossible", "fault-in-duplicate", "changed-after-signing", "wrong-runner",
		"refused-skew", "two-refused", "two-refused-skew", "one-refused", "duplicate-refusal-skew",
		"late-ack-skew", "stale-skew", "timeout-skew",
	} {
		names = append(names, "TestContinuityMatrix/"+scenario)
	}
	return names
}

func sources() (map[string]string, error) {
	sums := map[string]string{}
	files := []string{"go.mod", ".golangci.yml", "Dockerfile", "docs/directives.json", "internal/resilience/study.go", population}
	err := fs.WalkDir(os.DirFS("."), fixtures, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(name, "_test.go") {
			return fmt.Errorf("unexpected study file %s", name)
		}
		files = append(files, name)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		data, e := host.Read(name)
		if e != nil {
			return nil, e
		}
		sums[name] = host.Sum(data)
	}
	return sums, nil
}

// Require a start and a terminal result for each test, including children.
// In particular a skipped child or a second copy of a pass cannot count.
func reconcile(log string, expected []string) error {
	started := map[string]bool{}
	passed := map[string]bool{}
	var names []string
	complete := false
	for line := range strings.Lines(log) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "PASS" {
			if complete || len(fields) != 1 {
				return errors.New("duplicate or malformed terminal")
			}
			complete = true
			continue
		}
		if fields[0] != "===" && fields[0] != "---" {
			if fields[0] == "FAIL" || complete && fields[0] != "ok" {
				return errors.New("unexpected test termination")
			}
			continue
		}
		if complete || len(fields) < 3 {
			return errors.New("truncated or late test event")
		}
		name := fields[2]
		switch fields[0] + " " + fields[1] {
		case "=== RUN":
			if started[name] {
				return fmt.Errorf("duplicate %s", name)
			}
			if parent, _, child := strings.Cut(name, "/"); child {
				if parent != "TestContinuityMatrix" || !started[parent] {
					return fmt.Errorf("unplanned child %s", name)
				}
			}
			names = append(names, name)
			started[name] = true
		case "--- PASS:":
			if !started[name] || passed[name] {
				return fmt.Errorf("unexpected pass %s", name)
			}
			passed[name] = true
		default:
			return fmt.Errorf("unexpected test event %s", line)
		}
	}
	slices.Sort(names)
	want := slices.Sorted(slices.Values(expected))
	if !complete || !maps.Equal(started, passed) || !slices.Equal(names, want) {
		return fmt.Errorf("incomplete run: %d tests, %d passes, expected %d", len(started), len(passed), len(want))
	}
	return nil
}

func (r record) validate(v string) error {
	if r.Compiler != "go"+v+" linux/amd64" || r.Database != PostgresImage || !r.Start.Before(r.End) || r.Start.IsZero() {
		return errors.New("invalid study environment")
	}
	var doc struct{ Version string }
	data, err := host.Read("docs/directives.json")
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &doc); err != nil {
		return err
	}
	expected, err := sources()
	if err != nil {
		return err
	}
	if r.Edition == "" || r.Edition != doc.Version || !maps.Equal(expected, r.Sources) {
		return errors.New("changed resilience inputs")
	}
	if err = reconcile(r.Race, wantGo()); err != nil {
		return err
	}
	if err = verifyClosure(r.Closure); err != nil {
		return err
	}
	for _, witness := range []string{"both commits accepted, remaining=0", "SQLSTATE=40001, whole decision retried, remaining=1", "same-session control left none"} {
		if strings.Count(r.SQL, witness) != 1 {
			return fmt.Errorf("missing or repeated PostgreSQL observation %q", witness)
		}
	}
	return reconcile(r.SQL, []string{"TestSQLWriteSkew", "TestSQLScope"})
}

// Keep the additional trial separate from the historical B36-B42 counts.
// A successful process with no selected tests is not a measurement.
func verifyClosure(log string) error {
	const first = "AAC: released 300 units, missing payroll/7/B/1, excess payroll/7/A/1"
	const counts = "X02-M1: triples=27 valid=6 incorrect=21 A=21 B=21 B-only=0 edges=5"
	if err := reconcile(log, []string{"TestPopulationClosure"}); err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSpace(log), "\n")
	if len(lines) < 5 || !strings.HasPrefix(lines[0], "=== RUN") ||
		!strings.HasSuffix(lines[1], ": "+first) || !strings.HasSuffix(lines[2], ": "+counts) ||
		!strings.HasPrefix(lines[3], "--- PASS:") || strings.Count(log, "X02-M1:") != 1 ||
		strings.Count(log, "AAC:") != 1 {
		return errors.New("unexpected population witness or totals")
	}
	return nil
}

// Verify binds the two public records to this checkout.
func Verify() error {
	for _, v := range []string{"1.26.12", "1.27.5"} {
		data, err := host.Read("evidence/resilience-" + v + ".json")
		if err != nil {
			return err
		}
		var r record
		if err = contract.Decode(data, &r); err != nil {
			return err
		}
		if err = r.validate(v); err != nil {
			return err
		}
	}
	return nil
}

func container() []string {
	return []string{"run", "--rm", "--platform=linux/amd64", "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--cpus=4", "--pids-limit=512", "--memory=3g", "--tmpfs=/tmp:exec,size=2g"}
}

func (r *record) execute(ctx context.Context, image, dir, root string) error {
	base := append(container(), "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "-e", "GOPROXY=off", "-e", "GOMAXPROCS=4", "-e", "GOWORK=off", "-v", root+"/"+fixtures+":/src/study:ro", "-v", root+"/go.mod:/src/go.mod:ro", "-v", root+"/.golangci.yml:/src/.golangci.yml:ro", "-w", "/src")
	// Normal package discovery skips testdata. Check the database probe
	// explicitly in both compiler environments before running its binary.
	const path = "./study/testdata/postgres"
	for _, check := range [][]string{
		{"goimports1.26", "-l", path}, {"gofmt1.26", "-l", path}, {"go", "vet", path},
		{"golangci-lint", "run", "-c", "/src/.golangci.yml", path}, {"gdcscheck", path},
	} {
		args := append(slices.Clone(base), image)
		out, checkErr := host.Capture(ctx, "docker", append(args, check...)...)
		if checkErr != nil {
			return fmt.Errorf("SQL fixture %s: %w", check[0], checkErr)
		}
		if check[1] == "-l" && len(out) != 0 {
			return fmt.Errorf("SQL fixture %s: %s", check[0], out)
		}
	}
	version, err := host.Capture(ctx, "docker", append(slices.Clone(base), image, "go", "version")...)
	if err != nil {
		return err
	}
	r.Compiler = strings.TrimPrefix(strings.TrimSpace(string(version)), "go version ")
	race, err := host.Capture(ctx, "docker", append(slices.Clone(base), image, "go", "test", "-race", "-v", "-count=1", "-timeout=90s", "./study")...)
	if err != nil {
		return fmt.Errorf("race trial: %w, output %.2000s", err, race)
	}
	r.Race = string(race)
	closure := append(slices.Clone(base), "-v", root+"/"+population+":/src/closure/population_test.go:ro",
		image, "go", "test", "-race", "-v", "-count=1", "-timeout=90s", "./closure")
	observed, err := host.Capture(ctx, "docker", closure...)
	if err != nil {
		return fmt.Errorf("population trial: %w, output %.2000s", err, observed)
	}
	r.Closure = string(observed)
	build := append(slices.Clone(base), "-v", dir+":/out", "-e", "CGO_ENABLED=0", image, "go", "test", "-c", "-trimpath", "-o", "/out/probe", "./study/testdata/postgres")
	if _, err = host.Capture(ctx, "docker", build...); err != nil {
		return err
	}
	args := append(container(), "--user", "postgres", "--entrypoint", "/probe", "-v", dir+"/probe:/probe:ro", PostgresImage, "-test.v", "-test.timeout=150s")
	sql, err := host.Capture(ctx, "docker", args...)
	if err != nil {
		return fmt.Errorf("database trial: %w", err)
	}
	r.SQL = string(sql)
	return nil
}

// Run mounts only the fixtures, module declaration and lint policy.
// PostgreSQL sees one read-only test executable and a private temporary disk.
func Run(ctx context.Context, v string, release bool) (err error) {
	image, err := adopt.Image(ctx, "build/kit", v)
	if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil || os.Getuid() == 0 || strings.ContainsAny(root, ",:\n\r") {
		return errors.New("use a regular account and a local path")
	}
	dir, err := os.MkdirTemp(root+"/build", "resilience-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	src, err := sources()
	if err != nil {
		return err
	}
	data, err := host.Read("docs/directives.json")
	if err != nil {
		return err
	}
	var doc struct{ Version string }
	if err = json.Unmarshal(data, &doc); err != nil {
		return err
	}
	r := record{Edition: doc.Version, Database: PostgresImage, Sources: src, Start: time.Now().UTC()}
	if err = r.execute(ctx, image, dir, root); err != nil {
		return err
	}
	r.End = time.Now().UTC()
	if err = r.validate(v); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	folder := "build"
	if release {
		folder = "evidence"
	}
	return host.Write(filepath.Join(folder, "resilience-"+v+".json"), append(raw, '\n'))
}
