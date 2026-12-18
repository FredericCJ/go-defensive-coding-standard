// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

// A clean worktree alone can still contain a staged change that does not
// belong to the revision named in the SPDX source information.
func committedIndex(ctx context.Context, revision string) ([]byte, error) {
	if _, err := host.Capture(ctx, "git", "--no-replace-objects", "diff", "--cached", "--quiet", revision, "--"); err != nil {
		return nil, fmt.Errorf("index differs from distribution revision: %w", err)
	}
	return host.Capture(ctx, "git", "ls-files", "--stage", "-z")
}

var blobID = regexp.MustCompile(`^[a-f0-9]{40}([a-f0-9]{24})?$`)

// Read the Git blob independently. A stat-cache hit or an index hint such
// as assume-unchanged cannot establish the identity of bytes read from disk.
func matchBlob(ctx context.Context, mode string, data []byte) error {
	fields := strings.Fields(mode)
	if len(fields) != 3 || !blobID.MatchString(fields[1]) {
		return errors.New("invalid blob identifier")
	}
	expected, err := host.Capture(ctx, "git", "--no-replace-objects", "cat-file", "blob", fields[1])
	if err != nil {
		return err
	}
	if !bytes.Equal(expected, data) {
		return errors.New("source differs from the indexed blob")
	}
	return nil
}
