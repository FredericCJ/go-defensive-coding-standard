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
	"os"
	"path/filepath"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

func install(kit string) (result error) {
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
		name := "gdcs-" + edition + "-" + group + ".tar.gz"
		data, readErr := checkio.Read(filepath.Join("dist", name))
		if readErr != nil {
			return readErr
		}
		if strings.Count("\n"+string(checksums), "\n"+checkio.Sum(data)+"  "+name+"\n") != 1 {
			return fmt.Errorf("missing or invalid checksum for %s", name)
		}
		if err = extract(root, data); err != nil {
			return fmt.Errorf("unpack %s: %w", name, err)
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
