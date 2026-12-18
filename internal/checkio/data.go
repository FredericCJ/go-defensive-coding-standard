// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package checkio defines the input and output boundaries of the checker.
package checkio

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
)

// MaxBytes bounds each JSON document and captured command output.
const MaxBytes = 64 << 20

// Read returns the complete contents of a regular input up to MaxBytes.
func Read(path string) ([]byte, error) {
	file, err := os.OpenFile(filepath.Clean(path), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	data, readErr := ReadFile(file)
	return data, errors.Join(readErr, file.Close())
}

// ReadFile leaves ownership of file with its caller.
func ReadFile(file *os.File) ([]byte, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxBytes {
		return nil, fmt.Errorf("invalid or oversized input %q", file.Name())
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("input grew beyond limit %q", file.Name())
	}
	return data, nil
}

// Sum returns a lowercase SHA-256 digest.
func Sum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// Digest streams an artifact that may be too large to load in memory.
func Digest(path string) (string, error) {
	file, err := os.OpenFile(filepath.Clean(path), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(h, file)
	if err = errors.Join(err, file.Close()); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Load decodes a single unambiguous JSON document.
func Load(path string, dst any) error {
	data, err := Read(path)
	if err != nil {
		return err
	}
	if err := Decode(data, dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Decode checks duplicate keys before decoding into dst. Integer precision is
// retained for evidence comparisons. Object field validation belongs to callers.
func Decode(data []byte, dst any) error {
	if len(data) > MaxBytes {
		return errors.New("oversized JSON")
	}
	return contract.Decode(data, dst)
}

// Save writes private report files, refusing to overwrite an existing path.
func Save(path string, value any) error {
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	return errors.Join(enc.Encode(value), file.Close())
}
