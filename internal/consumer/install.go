// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package consumer exercises the built adopter bundles in a clean checkout.
// It only accepts local build outputs already trusted for execution.
package consumer

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func install(kit, lessons string) (result error) {
	var doc map[string]any
	if err := checkio.Load("docs/directives.json", &doc); err != nil {
		return err
	}
	edition, ok := doc["version"].(string)
	if !ok || edition == "" || filepath.Base(edition) != edition {
		return errors.New("invalid edition")
	}
	checksums, err := checkio.Read("dist/SHA256SUMS")
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(kit)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, root.Close()) }()
	for _, group := range []string{"config", "conformity", "ci"} {
		if err = unpack(root, edition, group, checksums); err != nil {
			return err
		}
	}
	for _, name := range []string{"bin/gdcs", "bin/gdcscheck"} {
		info, statErr := root.Stat(name)
		if statErr != nil {
			return statErr
		}
		if info.Mode().Perm()&0o100 == 0 {
			return fmt.Errorf("not executable: %s", name)
		}
	}
	school, err := os.OpenRoot(lessons)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, school.Close()) }()
	if err = unpack(school, edition, "classroom", checksums); err != nil {
		return err
	}
	return verifyLessons(school)
}

func unpack(root *os.Root, edition, group string, checksums []byte) error {
	name := "gdcs-" + edition + "-" + group + ".tar.gz"
	data, err := checkio.Read(filepath.Join("dist", name))
	if err != nil {
		return err
	}
	if strings.Count("\n"+string(checksums), "\n"+checkio.Sum(data)+"  "+name+"\n") != 1 {
		return fmt.Errorf("missing or invalid checksum for %s", name)
	}
	if err = extract(root, data); err != nil {
		return fmt.Errorf("unpack %s: %w", name, err)
	}
	return nil
}

// Compare the extracted labs, tests and catalogue with the inputs exercised
// by the study. Student modules must stay outside the adopter's module tree.
func verifyLessons(school *os.Root) error {
	for _, start := range []string{"classroom", "docs/mistakes.json"} {
		err := fs.WalkDir(os.DirFS("."), start, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("invalid classroom input %s", path)
			}
			want, err := checkio.Read(path)
			if err != nil {
				return err
			}
			got, err := school.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.Equal(got, want) {
				return fmt.Errorf("stale lesson %s", path)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func extract(root *os.Root, data []byte) (result error) {
	zipped, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, zipped.Close()) }()
	// Bound expansion even for long padding or large metadata.
	stream := &io.LimitedReader{R: zipped, N: 256 << 20}
	archive := tar.NewReader(stream)
	seen := make(map[string]bool)
	for {
		header, readErr := archive.Next()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return readErr
		}
		name := header.Name
		if header.Typeflag != tar.TypeReg || !filepath.IsLocal(name) || filepath.Clean(name) != name ||
			header.Size < 0 || header.Size > checkio.MaxBytes || seen[name] || len(seen) >= 4096 {
			return fmt.Errorf("unsafe or duplicate archive member %q", name)
		}
		seen[name] = true
		body, bodyErr := io.ReadAll(archive)
		if bodyErr != nil {
			return bodyErr
		}
		if int64(len(body)) != header.Size {
			return io.ErrUnexpectedEOF
		}
		if err = member(root, name, body, header.Mode&0o100 != 0); err != nil {
			return err
		}
	}
	if _, err = io.Copy(io.Discard, stream); err != nil {
		return err
	}
	if stream.N == 0 || len(seen) == 0 {
		return errors.New("oversized or empty archive")
	}
	return nil
}

func member(root *os.Root, name string, data []byte, executable bool) error {
	mode := os.FileMode(0o600)
	if executable {
		mode = 0o700
	}
	info, err := root.Stat(name)
	if err == nil {
		// Shared licensing and profile files may appear in multiple bundles.
		old, readErr := root.ReadFile(name)
		if readErr != nil {
			return readErr
		}
		if !bytes.Equal(data, old) || info.Mode().Perm() != mode {
			return fmt.Errorf("conflicting member %q", name)
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	return root.WriteFile(name, data, mode)
}
