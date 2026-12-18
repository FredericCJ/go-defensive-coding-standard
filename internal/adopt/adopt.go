// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package adopt runs the installed reference kit outside the project being assessed.
package adopt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func versionOK(version string) bool { return version == "1.26.12" || version == "1.27.5" }

// Image builds from an independent, verified kit directory. Return the image
// ID so that concurrent builders never select each other's tags.
func Image(ctx context.Context, kit, version string) (string, error) {
	if !versionOK(version) {
		return "", errors.New("unsupported GO_VERSION")
	}
	kit, err := filepath.Abs(kit)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, "docker", "build", "-q", "--platform=linux/amd64")
	cmd.Args = append(cmd.Args, "--build-arg", "GO_VERSION="+version, kit)
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 5 * time.Second
	data, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("build reference kit: %w", err)
	}
	id := strings.TrimSpace(string(data))
	sum, ok := strings.CutPrefix(id, "sha256:")
	if !ok || len(sum) != 64 || strings.Trim(sum, "0123456789abcdef") != "" {
		return "", errors.New("invalid Docker image identity")
	}
	return id, nil
}

// Mount returns the read-only project mount with private references masked.
func Mount(root string) ([]string, error) {
	if !filepath.IsAbs(root) || strings.ContainsAny(root, ":\n\r,") {
		return nil, errors.New("unsupported checkout path")
	}
	args := []string{"--mount", "type=bind,src=" + root + ",dst=/src,readonly"}
	info, err := os.Lstat(filepath.Join(root, ".references"))
	if errors.Is(err, os.ErrNotExist) {
		return args, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("unsafe private directory")
	}
	return append(args, "--tmpfs=/src/.references:ro,noexec,nosuid,nodev"), nil
}

// Command creates a resource-bounded Linux reference job without privileges.
func Command(ctx context.Context) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "docker", "run", "--rm", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--memory=5g", "--pids-limit=1024", "--platform=linux/amd64")
	cmd.WaitDelay = 5 * time.Second
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	return cmd
}

// Run selects the current installed kit and forwards check options. The
// calibration must pass before any project result can be accepted.
func Run(ctx context.Context, args []string) (int, error) {
	version := os.Getenv("GO_VERSION")
	if version == "" {
		version = "1.27.5"
	}
	if !versionOK(version) {
		return 2, errors.New("set GO_VERSION to a supported compiler")
	}
	for _, arg := range args {
		name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if name == "report-dir" || name == "conformity" {
			return 2, errors.New("use check directly for custom report or assessment mounts")
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return 2, err
	}
	kit := filepath.Dir(filepath.Dir(exe))
	root, err := os.Getwd()
	if err != nil {
		return 2, err
	}
	if rel, relErr := filepath.Rel(root, kit); relErr != nil || filepath.IsLocal(rel) {
		return 2, errors.New("install the kit outside the checked project")
	}
	mounts, err := Mount(root)
	if err != nil {
		return 2, err
	}
	id, err := Image(ctx, kit, version)
	if err != nil {
		return 2, err
	}
	if err = calibrate(ctx, mounts, id); err != nil {
		return 2, err
	}
	return check(ctx, mounts, id, version, args)
}

func calibrate(ctx context.Context, mounts []string, id string) error {
	cmd := Command(ctx)
	cmd.Args = append(cmd.Args, mounts...)
	cmd.Args = append(cmd.Args, "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "--cpus=4", "--network=none", id, "gdcs", "test-profile")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("profile calibration: %w", err)
	}
	return nil
}

func check(ctx context.Context, mounts []string, id, version string, args []string) (code int, err error) {
	out, err := os.MkdirTemp("", "gdcs-report-")
	if err != nil {
		return 2, err
	}
	defer func() {
		if cleanup := os.RemoveAll(out); cleanup != nil {
			code = 2
			err = errors.Join(err, cleanup)
		}
	}()
	if strings.ContainsAny(out, ",:\n\r") {
		return 2, errors.New("unsafe temporary directory")
	}
	cmd := Command(ctx)
	cmd.Args = append(cmd.Args, mounts...)
	if db := os.Getenv("GDCS_DB"); db != "" {
		if !filepath.IsAbs(db) || strings.ContainsAny(db, ",:\r\n") {
			return 2, errors.New("GDCS_DB must be an absolute database directory")
		}
		database, openErr := os.OpenRoot(db)
		if openErr != nil {
			return 2, openErr
		}
		file, dbErr := database.Stat("index/db.json")
		if dbErr = errors.Join(dbErr, database.Close()); dbErr != nil {
			return 2, dbErr
		}
		if !file.Mode().IsRegular() || file.Size() == 0 {
			return 2, errors.New("absent database index")
		}
		cmd.Args = append(cmd.Args, "--network=none", "--mount", "type=bind,src="+db+",dst=/db,readonly", "-e", "GOVULNDB=file:///db")
	}
	cmd.Args = append(cmd.Args, "--cpus=4", "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "--mount", "type=bind,src="+out+",dst=/out", id, "gdcs", "check", "--report-dir", "/out")
	cmd.Args = append(cmd.Args, args...)
	runErr := cmd.Run()
	if err = publish(out, version); err != nil {
		return 2, errors.Join(runErr, err)
	}
	if runErr == nil {
		return 0, nil
	}
	var exit *exec.ExitError
	if errors.As(runErr, &exit) && exit.ExitCode() == 1 {
		return 1, runErr
	}
	return 2, runErr
}

func publish(out, version string) (err error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	const reports = "gdcs-reports"
	if err = root.MkdirAll(reports, 0o700); err != nil {
		return err
	}
	info, err := root.Lstat(reports)
	if err != nil || !info.IsDir() {
		return errors.New("unsafe report directory")
	}
	stage, err := os.MkdirTemp(reports, ".run-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.RemoveAll(stage)) }()
	files, err := os.ReadDir(out)
	if err != nil {
		return err
	}
	for _, entry := range files {
		if !entry.Type().IsRegular() {
			return errors.New("unexpected report type")
		}
		data, readErr := checkio.Read(filepath.Join(out, entry.Name()))
		if readErr != nil {
			return readErr
		}
		if err = root.WriteFile(filepath.Join(stage, entry.Name()), data, 0o600); err != nil {
			return err
		}
	}
	dest := filepath.Join(reports, version)
	backup := stage + ".previous"
	if err = root.Rename(dest, backup); errors.Is(err, os.ErrNotExist) {
		return root.Rename(stage, dest)
	} else if err != nil {
		return err
	}
	if err = root.Rename(stage, dest); err != nil {
		return errors.Join(err, root.Rename(backup, dest))
	}
	return root.RemoveAll(backup)
}
