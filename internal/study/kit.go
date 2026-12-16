// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package study installs the reference toolchain and records study outcomes.
package study

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

// Kit builds reproducible static executables with the same approved compiler
// for both runner images. Only the listed public files enter the context.
func Kit(ctx context.Context) error {
	v, err := host.Capture(ctx, "go", "env", "GOVERSION", "GOOS", "GOARCH")
	if err != nil {
		return err
	}
	if strings.Join(strings.Fields(string(v)), "/") != "go1.27.5/linux/amd64" {
		return errors.New("build the kit with Go 1.27.5 for Linux amd64")
	}
	if err = os.MkdirAll("build/kit/bin", 0o750); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-o", "build/kit/bin/", "./cmd/gdcs", "./cmd/gdcscheck")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "CGO_ENABLED=0", "GOFLAGS=")
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 3 * time.Second
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("compile adoption tools: %w", err)
	}
	return stage()
}

// Stage installs the two verified executables built in the CI toolchain.
func Stage() error {
	for _, name := range []string{"gdcs", "gdcscheck"} {
		path := filepath.Join("build/new", name)
		info, err := buildinfo.ReadFile(path)
		if err != nil {
			return err
		}
		if err = check(info, name); err != nil {
			return err
		}
		if err = os.MkdirAll("build/kit/bin", 0o750); err != nil {
			return err
		}
		dst := filepath.Join("build/kit/bin", name)
		if old, e := os.Stat(dst); e == nil {
			current, statErr := os.Stat(path)
			if statErr != nil {
				return statErr
			}
			if os.SameFile(old, current) {
				continue
			}
			if err = os.Remove(dst); err != nil {
				return err
			}
		}
		if err = os.Link(path, dst); err != nil {
			return err
		}
	}
	return stage()
}
func check(info *debug.BuildInfo, name string) error {
	settings := map[string]string{}
	for _, item := range info.Settings {
		settings[item.Key] = item.Value
	}
	if info.GoVersion != "go1.27.5" || info.Path != "github.com/FredericCJ/go-defensive-coding-standard/v4/cmd/"+name || settings["GOOS"] != "linux" || settings["GOARCH"] != "amd64" || settings["CGO_ENABLED"] != "0" || settings["-trimpath"] != "true" {
		return fmt.Errorf("unexpected build for %s", name)
	}
	return nil
}
func stage() error {
	var err error
	for _, file := range []string{"tools/toolchain.json", "docs/directives.json", "standard/controls.json", "ci/kit/Dockerfile", "ci/kit/.dockerignore"} {
		data, readErr := host.Read(file)
		if readErr != nil {
			return readErr
		}
		name := filepath.Join("build/kit", strings.TrimPrefix(file, "ci/kit/"))
		if err = host.Write(name, data); err != nil {
			return err
		}
	}
	return nil
}
