// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package benchmark

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

const (
	tag     = "b6a194d74276d2183b1cab21fe7ee2c114c3fd0a"
	commit  = "e976edd729abaa088a172b03f0416862f48e0f6e"
	taskKey = "GDCS_MEASURE_CHILD"
	rounds  = 6
)

type image struct {
	ID    string       `json:"id"`
	Bytes int64        `json:"bytes"`
	Tools installation `json:"tools"`
}

type comparison struct {
	Compiler     string           `json:"compiler"`
	Images       map[string]image `json:"images"`
	Observations []observation    `json:"observations"`
	Allocations  []allocations    `json:"goCalls"`
}

type record struct {
	Copyright string       `json:"SPDX-FileCopyrightText"`
	License   string       `json:"SPDX-License-Identifier"`
	Tag       string       `json:"referenceTag"`
	Commit    string       `json:"referenceCommit"`
	Source    artifact     `json:"archive"`
	Database  string       `json:"databaseSHA256"`
	Started   time.Time    `json:"started"`
	Results   []comparison `json:"comparisons"`
}

func baseline(ctx context.Context, dir string) (artifact, error) {
	signer, err := filepath.Abs(".github/allowed_signers")
	if err != nil {
		return artifact{}, err
	}
	cfg := "gpg.ssh.allowedSignersFile=" + signer
	for _, cmd := range [][]string{{"verify-tag", tag}, {"verify-commit", commit}} {
		if _, err = host.Capture(ctx, "git", "--no-replace-objects", "-c", cfg, cmd[0], cmd[1]); err != nil {
			return artifact{}, err
		}
	}
	oid, err := host.Capture(ctx, "git", "--no-replace-objects", "rev-parse", tag+"^{}")
	if err != nil {
		return artifact{}, err
	}
	if strings.TrimSpace(string(oid)) != commit {
		return artifact{}, errors.New("unexpected v3.1.0 commit")
	}
	archive := filepath.Join(dir, "baseline.tar")
	if _, err = host.Capture(ctx, "git", "--no-replace-objects", "archive", "--format=tar", "--output="+archive, commit, "--", ".golangci.yml", fixture,
		"tools/check-go.py", "tools/conformity.py", "tools/diagnostics.py", "tools/toolchain.json"); err != nil {
		return artifact{}, err
	}
	if _, err = host.Capture(ctx, "tar", "-C", dir, "--one-top-level=reference", "-xf", archive); err != nil {
		return artifact{}, err
	}
	return identify(archive)
}

func databaseDigest(db string) (string, error) {
	if !filepath.IsAbs(db) || strings.ContainsAny(db, ",:\n\r") {
		return "", errors.New("set GDCS_DB to an absolute extracted database directory")
	}
	root, err := os.OpenRoot(db)
	if err != nil {
		return "", err
	}
	var digest strings.Builder
	err = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(path, ".json") || (!strings.HasPrefix(path, "ID/") && !strings.HasPrefix(path, "index/")) {
			return errors.New("unexpected database file")
		}
		d, e := host.FileSum(root, path)
		if e != nil {
			return e
		}
		_, e = fmt.Fprintln(&digest, d, path)
		return e
	})
	if err = errors.Join(err, root.Close()); err != nil {
		return "", err
	}
	if digest.Len() == 0 {
		return "", errors.New("empty database")
	}
	return host.Sum([]byte(digest.String())), nil
}

func runner(ctx context.Context, compiler, edition string) (image, error) {
	name := "gdcs-reference:" + compiler
	if edition == current {
		raw, err := host.Capture(ctx, "docker", "build", "--quiet", "--build-arg", "GO_VERSION="+compiler, "build/kit")
		if err != nil {
			return image{}, err
		}
		name = strings.TrimSpace(string(raw))
		if !strings.HasPrefix(name, "sha256:") {
			return image{}, errors.New("invalid docker build result")
		}
	}
	raw, err := host.Capture(ctx, "docker", "image", "inspect", "--format", "{{.Id}} {{.Size}}", name)
	if err != nil {
		return image{}, err
	}
	id, size, ok := strings.Cut(strings.TrimSpace(string(raw)), " ")
	if !ok || !strings.HasPrefix(id, "sha256:") || len(id) != 71 {
		return image{}, errors.New("invalid Docker image identity")
	}
	n, err := strconv.ParseInt(size, 10, 64)
	if err != nil || n <= 0 {
		return image{}, errors.New("invalid Docker image size")
	}
	return image{ID: id, Bytes: n}, nil
}

type container struct{ edition, id string }

func launch(ctx context.Context, base, db, edition, id string) (container, error) {
	exe, err := os.Executable()
	if err != nil {
		return container{}, err
	}
	for _, src := range []string{exe, base, db} {
		if strings.ContainsAny(src, ",:\n\r") {
			return container{}, errors.New("invalid bind path")
		}
	}
	out, err := host.Capture(ctx, "docker", "run", "--pull=never", "--detach", "--rm", "--network=none", "--read-only", "--cap-drop=ALL",
		"--security-opt=no-new-privileges", "--cpus=4", "--memory=4g", "--memory-swap=4g", "--pids-limit=512",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=2g,mode=1777",
		"--mount", "type=bind,src="+exe+",dst=/measure,readonly",
		"--mount", "type=bind,src="+base+",dst=/reference,readonly",
		"--mount", "type=bind,src="+db+",dst=/db,readonly",
		"-e", "GOVULNDB=file:///db", "-e", "GOPROXY=off", "-e", "GOMAXPROCS=4", "-e", "GOWORK=off", id, "sleep", "900")
	if err != nil {
		return container{}, err
	}
	cid := strings.TrimSpace(string(out))
	if len(cid) != 64 || strings.Trim(cid, "0123456789abcdef") != "" {
		return container{}, errors.New("invalid container ID")
	}
	return container{edition, cid}, nil
}

func (c container) execute(ctx context.Context, mode string, target any) error {
	dir := project
	if mode == "prepare" {
		dir = "/tmp"
	}
	out, err := host.Capture(ctx, "docker", "exec", "--workdir", dir, "-e", taskKey+"="+c.edition+"/"+mode, c.id, "/measure", "benchmark")
	if err != nil {
		return fmt.Errorf("%s %s: %w", c.edition, mode, err)
	}
	// In-process allocation calls can print tool progress before the record.
	out = bytes.TrimSpace(out)
	return json.Unmarshal(out[bytes.LastIndexByte(out, '\n')+1:], target)
}

func (c container) remove(ctx context.Context) error {
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	_, err := host.Capture(bounded, "docker", "rm", "--force", c.id)
	return err
}

func verify(edition string, tools installation) error {
	if edition == reference {
		if tools.Driver.SHA != "af8a85a25242c0e47e9f6bdfcf7273ce38abd09ae87052a37663b5358c526d33" {
			return errors.New("legacy entry point differs from v3.1.0")
		}
		if tools.Analyzer.SHA != "27f7fa0d1d8717703b8c9da0dddf883cc0611d2a56b6b52e66b7038f4cee0b82" ||
			tools.Interpreter == nil || tools.Interpreter.SHA != "889c603f0d17cb54060951bcf4c4f9b8c9ebd9e52b392c70209bbb9755d797d9" {
			return errors.New("unexpected legacy analyzer or interpreter")
		}
		return nil
	}
	for name, got := range map[string]artifact{"gdcs": tools.Driver, "gdcscheck": tools.Analyzer} {
		want, err := identify("build/kit/bin/" + name)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("kit image differs from staged %s", name)
		}
	}
	return nil
}

func compare(ctx context.Context, base, db, version string) (result comparison, err error) {
	result.Compiler = version
	result.Images = map[string]image{}
	var pair []container
	var candidate container
	defer func() {
		for _, c := range pair {
			err = errors.Join(err, c.remove(ctx))
		}
	}()
	for _, edition := range []string{reference, current} {
		img, e := runner(ctx, version, edition)
		if e != nil {
			return result, e
		}
		c, e := launch(ctx, base, db, edition, img.ID)
		if e != nil {
			return result, e
		}
		pair = append(pair, c)
		if e = c.execute(ctx, "prepare", &img.Tools); e != nil {
			return result, e
		}
		if e = verify(edition, img.Tools); e != nil {
			return result, e
		}
		if img.Tools.Compiler != "go"+version || len(img.Tools.Toolchain) != 5 {
			return result, errors.New("unexpected compiler or missing common tooling")
		}
		if edition == current {
			candidate = c
			if !maps.Equal(result.Images[reference].Tools.Toolchain, img.Tools.Toolchain) {
				return result, errors.New("toolchain differs between samples")
			}
		}
		result.Images[edition] = img
	}
	for _, mode := range []string{"native", "layout"} {
		fingerprint := ""
		for round := 0; round <= rounds; round++ {
			slices.Reverse(pair)
			for _, c := range pair {
				var sample observation
				if err = c.execute(ctx, mode, &sample); err != nil {
					return result, err
				}
				if sample.Edition != c.edition || sample.Mode != mode || sample.Elapsed <= 0 || sample.CPU <= 0 || sample.PeakRSS <= 0 || sample.Digest == "" {
					return result, errors.New("incomplete comparison observation")
				}
				if fingerprint != "" && sample.Digest != fingerprint {
					return result, fmt.Errorf("%s: changed normalized %s reports", version, mode)
				}
				fingerprint = sample.Digest
				sample.Round = round
				result.Observations = append(result.Observations, sample)
			}
		}
	}
	for _, mode := range []string{"native", "layout"} {
		for range rounds {
			var a allocations
			if err = candidate.execute(ctx, "alloc-"+mode, &a); err != nil {
				return result, err
			}
			if a.Mode != mode || a.Objects == 0 || a.Bytes == 0 {
				return result, errors.New("incomplete allocation observation")
			}
			result.Allocations = append(result.Allocations, a)
		}
	}
	return result, nil
}

// Run is a maintainer-only comparison. It needs the local signed baseline,
// two legacy images, a staged kit and an extracted GDCS_DB snapshot.
func Run(ctx context.Context) (err error) {
	if task := os.Getenv(taskKey); task != "" {
		if os.Args[0] != "/measure" {
			return errors.New("worker requires the isolated runner")
		}
		return worker(ctx, task)
	}
	if runtime.GOARCH != "amd64" || runtime.GOOS != "linux" || runtime.Version() != "go1.27.5" {
		return errors.New("build the migration study with Go 1.27.5 for Linux amd64")
	}
	db := os.Getenv("GDCS_DB")
	rec := record{Copyright: "2026 FredericCJ", License: "MPL-2.0", Tag: tag, Commit: commit, Started: time.Now().UTC()}
	if rec.Database, err = databaseDigest(db); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "gdcs-migration-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if rec.Source, err = baseline(ctx, dir); err != nil {
		return err
	}
	for _, version := range []string{"1.26.12", "1.27.5"} {
		row, e := compare(ctx, filepath.Join(dir, "reference"), db, version)
		if e != nil {
			return e
		}
		rec.Results = append(rec.Results, row)
	}
	final, err := databaseDigest(db)
	if err != nil {
		return err
	}
	if rec.Database != final {
		return errors.New("database changed during comparison")
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return host.Write("evidence/migration/comparison.json", append(data, '\n'))
}
