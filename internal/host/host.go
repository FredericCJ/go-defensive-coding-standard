// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package host runs bounded, non-interactive maintenance tasks.
package host

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Read confines paths to the current checkout, including symlink resolution.
func Read(path string) (data []byte, err error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.ReadFile(path)
}

// Write atomically replaces a generated file inside the checkout.
func Write(path string, data []byte) (err error) {
	if !filepath.IsLocal(path) {
		return fmt.Errorf("expected local path %q", path)
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if err = root.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".pending"
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err == nil {
		err = root.Rename(tmp, path)
	}
	if err != nil {
		return errors.Join(err, root.Remove(tmp))
	}
	return nil
}

// Sum returns the lowercase SHA-256 digest of the original bytes.
func Sum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// FileSum streams one file from a known filesystem root.
func FileSum(root *os.Root, name string) (string, error) {
	f, err := root.Open(name)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	if err = errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Capture limits the lifetime and retained output of a local tool. Callers
// select a fixed executable. Arguments are not interpreted by a shell.
func Capture(ctx context.Context, exe string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch exe {
	case "docker":
		cmd = exec.CommandContext(ctx, "docker")
	case "git":
		cmd = exec.CommandContext(ctx, "git")
	case "gh":
		cmd = exec.CommandContext(ctx, "gh")
	case "go":
		cmd = exec.CommandContext(ctx, "go")
	case "gofmt":
		cmd = exec.CommandContext(ctx, "gofmt")
	case "uname":
		cmd = exec.CommandContext(ctx, "uname")
	case "gdcs":
		cmd = exec.CommandContext(ctx, "gdcs")
	case "gdcscheck":
		cmd = exec.CommandContext(ctx, "gdcscheck")
	case "pdftotext":
		cmd = exec.CommandContext(ctx, "pdftotext")
	case "pdfinfo":
		cmd = exec.CommandContext(ctx, "pdfinfo")
	case "pdftoppm":
		cmd = exec.CommandContext(ctx, "pdftoppm")
	case "pdffonts":
		cmd = exec.CommandContext(ctx, "pdffonts")
	case "pdftohtml":
		cmd = exec.CommandContext(ctx, "pdftohtml")
	case "qpdf":
		cmd = exec.CommandContext(ctx, "qpdf")
	case "reuse":
		cmd = exec.CommandContext(ctx, "reuse")
	case "ssh-keygen":
		cmd = exec.CommandContext(ctx, "ssh-keygen")
	case "gdcsdev":
		cmd = exec.CommandContext(ctx, "gdcsdev")
	case "tar":
		cmd = exec.CommandContext(ctx, "tar")
	case "golangci-lint":
		cmd = exec.CommandContext(ctx, "golangci-lint")
	case "govulncheck":
		cmd = exec.CommandContext(ctx, "govulncheck")

	default:
		return nil, fmt.Errorf("unknown tool %q", exe)
	}
	for _, arg := range args {
		if strings.ContainsAny(arg, "\r\n\x00") {
			return nil, errors.New("invalid command argument")
		}
		cmd.Args = append(cmd.Args, arg)
	}
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 3 * time.Second
	out := new(limited)
	cmd.Stdout = out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w", exe, err)
	}
	return out.data, nil
}

type limited struct{ data []byte }

func (b *limited) Write(p []byte) (int, error) {
	if len(p) > 64<<20-len(b.data) {
		return 0, errors.New("tool output exceeds 64 MiB")
	}
	b.data = append(b.data, p...)
	return len(p), nil
}
