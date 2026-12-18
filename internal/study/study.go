// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package study

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/adopt"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/trials"
)

type record struct {
	Owner    string            `json:"SPDX-FileCopyrightText"`
	License  string            `json:"SPDX-License-Identifier"`
	Compiler string            `json:"compiler"`
	Platform string            `json:"platform"`
	Source   map[string]string `json:"sha256"`
	Database string            `json:"database"`
	Modified string            `json:"databaseModified"`
	Started  time.Time         `json:"started"`
	Finished time.Time         `json:"finished"`
	Results  []result          `json:"results"`
}
type result struct {
	Counts   map[string]int      `json:"counts,omitempty"`
	Group    string              `json:"group"`
	Checks   int                 `json:"checks"`
	Compiler string              `json:"compiler"`
	Fuzz     uint64              `json:"fuzzExecutions,omitempty"`
	Cases    map[string][]string `json:"cases,omitempty"`
}

func groups() []string {
	return []string{"profile", "examples", "versions", "contrast", "projects", "security", "conformity", "analyzer", "rc2", "illustrations", "inventory"}
}

// Inside runs every controlled group with a shared ephemeral compiler cache.
func Inside(ctx context.Context, release bool) error {
	if _, err := os.Lstat(".references/private-canary"); !errors.Is(err, os.ErrNotExist) {
		return errors.New("private reference mount")
	}
	log, err := host.Capture(ctx, "gdcs", "test-profile")
	if err != nil {
		return fmt.Errorf("calibration: %w: %s", err, log)
	}
	if !bytes.Contains(log, []byte("30 corrected controls")) {
		return errors.New("missing calibration")
	}
	for _, group := range groups() {
		if err = trials.Run(ctx, group, release); err != nil {
			return err
		}
	}
	return nil
}

func inputs(ctx context.Context) (map[string]string, error) {
	data, err := host.Capture(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "go.mod", "go.sum", "cmd", "internal/check", "internal/checkio", "internal/diagnostics", "internal/profile", "internal/trials", "internal/records", "internal/assessment", "internal/security", "internal/contract", "internal/study", "internal/host", "internal/adopt", "classroom", "internal/lessons", "tests", "Dockerfile", ".dockerignore", "standard/illustrations", "standard/controls.json", "docs/standard.md", "docs/directives.json", "docs/project.example.json", "docs/project.schema.json", "docs/evidence.schema.json", "tools/toolchain.json", ".golangci.yml", ".editorconfig", ".gitattributes")
	if err != nil {
		return nil, err
	}
	hashes := make(map[string]string)
	for _, name := range strings.Split(strings.TrimRight(string(data), "\x00"), "\x00") {
		b, readErr := host.Read(name)
		if readErr != nil {
			return nil, readErr
		}
		hashes[name] = host.Sum(b)
	}
	return hashes, nil
}

func (r record) validate(version string, release bool) error {
	if r.Platform != "linux/amd64" || r.Compiler != version || !r.Finished.After(r.Started) || len(r.Results) != len(groups()) {
		return errors.New("unexpected calibration context")
	}
	if _, err := time.Parse(time.RFC3339, r.Modified); err != nil {
		return err
	}
	if release {
		if _, err := hex.DecodeString(r.Database); len(r.Database) != 64 || err != nil {
			return errors.New("missing database digest")
		}
	}
	expected := []int{62, 51, 3, 35, 35, 860, 166, 45, 194, 749, 11}
	if version == "1.27.5" {
		expected = []int{64, 51, 5, 40, 38, 860, 166, 45, 194, 749, 11}
	}
	if len(expected) != len(r.Results) {
		return errors.New("incomplete study")
	}
	for i, name := range groups() {
		v := r.Results[i]
		if v.Group != name || v.Checks != expected[i] || name != "inventory" && v.Compiler != version {
			return fmt.Errorf("missing %s result", name)
		}
		switch name {
		case "projects":
			if v.Fuzz == 0 {
				return errors.New("missing fuzz result")
			}
		case "security":
			if len(v.Cases["B14"]) != 9 || len(v.Cases["B15"]) != 17 || len(v.Cases["B16"]) != 10 || v.Counts["registerTests"] != 5 || v.Counts["ASVS"] != 253 || v.Counts["OSPS"] != 24 || v.Counts["SLSA"] != 7 {
				return errors.New("incomplete security study")
			}
		case "rc2":
			if v.Counts["controls"] != 21 || v.Counts["rejections"] != 17 {
				return errors.New("incomplete contract controls")
			}
		case "illustrations":
			if !maps.Equal(v.Counts, map[string]int{"compiled": 236, "contrasts": 52, "records": 92, "rejected": 2}) {
				return errors.New("unexpected illustration coverage")
			}
		default: // Other groups validate their specific outcomes at the source.
		}
	}
	return nil
}

// Verify binds both sets of structured outcomes to this tree.
func Verify(ctx context.Context) error {
	hashes, err := inputs(ctx)
	if err != nil {
		return err
	}
	for _, version := range []string{"1.26.12", "1.27.5"} {
		data, readErr := host.Read("evidence/release-" + version + ".json")
		if readErr != nil {
			return readErr
		}
		var r record
		if err = contract.Decode(data, &r); err != nil {
			return err
		}
		if err = r.validate(version, true); err != nil {
			return err
		}
		if !maps.Equal(hashes, r.Source) {
			for k, v := range r.Source {
				if hashes[k] != v {
					return fmt.Errorf("repeat study, changed %s", k)
				}
			}
			return errors.New("repeat study, added sources")
		}
	}
	return nil
}

func arguments(ctx context.Context, version string) ([]string, string, string, error) {
	id, err := adopt.Image(ctx, "build/kit", version)
	if err != nil {
		return nil, "", "", err
	}
	root, err := os.Getwd()
	if err != nil {
		return nil, "", "", err
	}
	mounts, err := adopt.Mount(root)
	if err != nil {
		return nil, "", "", err
	}
	db, digest, modified, err := database(ctx, version)
	if err != nil {
		return nil, "", "", err
	}
	mounts = append(mounts, "-e", "GOVULNDB=file:///db", "--mount", "type=bind,src="+db+",dst=/db,readonly")
	mounts = append(mounts, "--cpus=4", "-e", "GOMAXPROCS=4")
	if cpus := os.Getenv("GDCS_CPUSET"); cpus != "" {
		mounts = append(mounts, "--cpuset-cpus="+cpus)
	}
	return append(mounts, id), digest, modified, nil
}

// Self checks all implementation modules. Use a distinct, fresh report
// directory for each invocation. Module services are needed to build the tools.
func Self(ctx context.Context, version string) (err error) {
	args, _, _, err := arguments(ctx, version)
	if err != nil {
		return err
	}
	cmd := adopt.Command(ctx)
	// Match the checkout owner so Go can traverse private build directories.
	// Keep the non-root image default when invoked from a root shell.
	if os.Getuid() > 0 {
		// OpenSSH looks up the numeric UID even when keys are supplied by
		// absolute path. Supply a synthetic identity, never the host database.
		account, createErr := os.CreateTemp("", "gdcs-self-")
		if createErr != nil {
			return createErr
		}
		defer func() { err = errors.Join(err, os.Remove(account.Name())) }()
		if strings.ContainsAny(account.Name(), ",\n\r") || !filepath.IsAbs(account.Name()) {
			return errors.Join(errors.New("unsupported temporary path"), account.Close())
		}
		uid, gid := os.Getuid(), os.Getgid()
		_, writeErr := fmt.Fprintf(account, "gdcs:x:%d:%d::/tmp/home:/usr/sbin/nologin\n", uid, gid)
		if err = errors.Join(writeErr, account.Close()); err != nil {
			return err
		}
		cmd.Args = append(cmd.Args, "--user", fmt.Sprintf("%d:%d", uid, gid),
			"--mount", "type=bind,src="+account.Name()+",dst=/etc/passwd,readonly")
	}
	cmd.Args = append(cmd.Args, args...)
	cmd.Args = append(cmd.Args, "gdcs", "check", "--report-dir", "/tmp/self")
	return cmd.Run()
}

// Run records one compiler in an offline job with a read-only checkout.
func Run(ctx context.Context, version string, release bool) error {
	if release && os.Getenv("GDCS_DB") != "" {
		return errors.New("use GDCS_DB_ZIP to bind the database archive")
	}
	args, digest, modified, err := arguments(ctx, version)
	if err != nil {
		return err
	}
	src, err := inputs(ctx)
	if err != nil {
		return err
	}
	r := record{Owner: "2026 FredericCJ", License: "MPL-2.0", Compiler: version, Platform: "linux/amd64", Source: src, Database: digest, Modified: modified, Started: time.Now().UTC()}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := adopt.Command(ctx)
	cmd.Args = append(cmd.Args, "--network=none", "-v", exe+":/driver:ro")
	cmd.Args = append(cmd.Args, args...)
	cmd.Args = append(cmd.Args, "/driver", "inside")
	if release {
		cmd.Args = append(cmd.Args, "--release")
	}
	cmd.Stdout = nil
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("isolated study: %w", err)
	}
	r.Finished = time.Now().UTC()
	for line := range bytes.Lines(output) {
		var v result
		if err = contract.Decode(line, &v); err != nil {
			return err
		}
		r.Results = append(r.Results, v)
	}
	if err = r.validate(version, release); err != nil {
		return err
	}
	current, err := inputs(ctx)
	if err != nil {
		return err
	}
	if !maps.Equal(src, current) {
		return errors.New("inputs changed during study")
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	folder := "build"
	if release {
		folder = "evidence"
	}
	return host.Write(filepath.Join(folder, "release-"+version+".json"), append(data, '\n'))
}
