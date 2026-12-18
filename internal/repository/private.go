// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// Inspect index modes before opening any path. A clean working tree copy alone
// cannot certify the staged blob, and publication consumes the working tree.
func private(ctx context.Context, run runner) error {
	raw, err := run(ctx, nil, "git", "ls-files", "--stage", "-z")
	if err != nil {
		return err
	}
	if raw == "" || !strings.HasSuffix(raw, "\x00") {
		return errors.New("empty or truncated index")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	for row := range strings.SplitSeq(strings.TrimSuffix(raw, "\x00"), "\x00") {
		header, name, found := strings.Cut(row, "\t")
		metadata := strings.Fields(header)
		if !found || len(metadata) != 3 || !objectID.MatchString(metadata[1]) || metadata[2] != "0" {
			return errors.New("invalid or unmerged index entry")
		}
		if err = allowed(name, metadata[0]); err != nil {
			return err
		}
		actual, resolveErr := filepath.EvalSymlinks(filepath.Join(root, name))
		if resolveErr != nil {
			return resolveErr
		}
		if actual != filepath.Join(root, name) {
			return fmt.Errorf("unsafe path %q", name)
		}
		content, readErr := checkio.Read(actual)
		if readErr != nil {
			return readErr
		}
		blob, readErr := run(ctx, nil, "git", "cat-file", "blob", metadata[1])
		if readErr != nil {
			return readErr
		}
		if err = implementation(name, metadata[0], content); err != nil {
			return err
		}
		if err = implementation(name, metadata[0], []byte(blob)); err != nil {
			return err
		}
		location := "/mnt/wd-red-" + "6tb-1/"
		if bytes.Contains(content, []byte(location)) || strings.Contains(blob, location) {
			return fmt.Errorf("private location in %q", name)
		}
	}
	_, err = run(ctx, nil, "git", "check-ignore", "--no-index", "-q", ".references/coding/test")
	return err
}

func allowed(name, mode string) error {
	if !filepath.IsLocal(name) || filepath.Clean(name) != name || mode != "100644" && mode != "100755" {
		return fmt.Errorf("unsafe index entry %q", name)
	}
	lower := strings.ToLower(name)
	if slices.Contains(strings.Split(lower, "/"), ".references") ||
		slices.Contains([]string{".pdf", ".docx", ".zip"}, filepath.Ext(lower)) ||
		slices.Contains([]string{"identity_inspection.json", "metadata.json"}, filepath.Base(lower)) {
		return fmt.Errorf("review private or unexpected archive input %q", name)
	}
	return nil
}
