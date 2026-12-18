// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package artwork rebuilds the GigaGopher raster exports from their SVG master.
package artwork

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

const directory = "assets/gigagopher/"

// Run builds the checksum-pinned renderer and verifies all three decoded
// renditions before replacing any exports. Only a disposable directory is
// visible to the offline codecs. Run from the repository root.
func Run(ctx context.Context) (result error) {
	temp, err := os.MkdirTemp("", "gdcs-art-")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, os.RemoveAll(temp)) }()
	stage, err := os.OpenRoot(temp)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, stage.Close()) }()
	recipe, err := host.Read(directory + "Dockerfile")
	if err != nil {
		return err
	}
	if err = stage.WriteFile("Dockerfile", recipe, 0o600); err != nil {
		return err
	}
	image, err := host.Capture(ctx, "docker", "build", "--platform", "linux/amd64", "-q", temp)
	if err != nil {
		return err
	}
	digest := strings.TrimSpace(string(image))
	if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(digest) {
		return errors.New("missing renderer image digest")
	}
	master, err := host.Read(directory + "gigagopher.svg")
	if err != nil {
		return err
	}
	if err = stage.WriteFile("master.svg", master, 0o600); err != nil {
		return err
	}
	runner := renderer{
		"run", "--rm", "--platform", "linux/amd64", "--network", "none",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--read-only",
		"--pids-limit", "128", "--cpus", "2", "--memory", "1g", "--tmpfs", "/tmp",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"-w", "/output", "--mount", "type=bind,source=" + temp + ",target=/output", digest,
	}
	sum, err := runner.render(ctx)
	if err != nil {
		return err
	}
	current, err := host.Read(directory + "gigagopher.svg")
	if err != nil {
		return err
	}
	if !bytes.Equal(master, current) {
		return errors.New("SVG master changed during render")
	}
	for _, name := range []string{"gigagopher.png", "gigagopher.webp", "gigagopher.jxl"} {
		data, readErr := stage.ReadFile(name)
		if readErr != nil {
			return readErr
		}
		old, readErr := host.Read(directory + name)
		if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return readErr
		}
		if !bytes.Equal(old, data) {
			if err = host.Write(directory+name, data); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintln(os.Stdout, "Verified 2048 × 2048 PNG, WebP and JPEG XL. RGBA SHA-256", sum)
	return err
}

type renderer []string

func (r renderer) run(ctx context.Context, args ...string) ([]byte, error) {
	return host.Capture(ctx, "docker", slices.Concat([]string(r), args)...)
}

func (r renderer) render(ctx context.Context) (string, error) {
	for _, step := range [][]string{
		{"resvg", "--width", "2048", "master.svg", "master.png"},
		{"optipng", "-quiet", "-o2", "-out", "gigagopher.png", "master.png"},
		{"cwebp", "-quiet", "-z", "9", "-exact", "master.png", "-o", "gigagopher.webp"},
		{"cjxl", "--quiet", "-d", "0", "--keep_invisible=1", "-e", "8", "master.png", "gigagopher.jxl"},
		{"dwebp", "-quiet", "gigagopher.webp", "-o", "webp.png"},
		{"djxl", "--quiet", "gigagopher.jxl", "jxl.png"},
	} {
		if _, err := r.run(ctx, step...); err != nil {
			return "", fmt.Errorf("%s: %w", step[0], err)
		}
	}
	reference, err := r.rgba(ctx, "master.png")
	if err != nil {
		return "", err
	}
	for _, name := range []string{"gigagopher.png", "webp.png", "jxl.png"} {
		data, decodeErr := r.rgba(ctx, name)
		if decodeErr != nil {
			return "", decodeErr
		}
		// Compare straight RGBA including the colors of fully transparent pixels.
		if !bytes.Equal(data, reference) {
			return "", fmt.Errorf("%s differs from master", name)
		}
	}
	return host.Sum(reference), nil
}

func (r renderer) rgba(ctx context.Context, name string) ([]byte, error) {
	size, err := r.run(ctx, "magick", "identify", "-format", "%wx%h", name)
	if err != nil {
		return nil, err
	}
	if string(size) != "2048x2048" {
		return nil, fmt.Errorf("unexpected %s dimensions %q", name, size)
	}
	data, err := r.run(ctx, "magick", name, "-depth", "8", "rgba:-")
	if err != nil {
		return nil, err
	}
	if len(data) != 2048*2048*4 {
		return nil, fmt.Errorf("unexpected RGBA size for %s: %d", name, len(data))
	}
	return data, nil
}
