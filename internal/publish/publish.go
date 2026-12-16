// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package publish renders the versioned handbook and validation report.
package publish

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)

const (
	repo     = "https://github.com/FredericCJ/go-defensive-coding-standard"
	base     = "/go-defensive-coding-standard/"
	fontDir  = "build/fonts"
	hugoDir  = "build/hugo"
	dataFile = hugoDir + "/data/rules.json"
)

// Run builds the selected output from the root of a clean project checkout.
// The site and PDF both require the verified fonts to be staged first.
func Run(ctx context.Context, mode string) (err error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if mode == "fonts" {
		return fonts(ctx, root, true)
	}
	if mode != "site" && mode != "pdf" {
		return fmt.Errorf("unsupported publication mode %q", mode)
	}
	if err = fonts(ctx, root, false); err != nil {
		return err
	}
	current, err := prepare(root, root.FS(), false)
	if err != nil {
		return err
	}
	if mode == "pdf" {
		return current.books(ctx)
	}
	return current.publish(ctx)
}

func write(root *os.Root, name string, data []byte) error {
	if err := root.MkdirAll(path.Dir(name), 0o750); err != nil {
		return err
	}
	return root.WriteFile(name, data, 0o600)
}

func copyFile(root *os.Root, src fs.FS, from, to string) error {
	data, err := fs.ReadFile(src, from)
	if err != nil {
		return err
	}
	return write(root, to, data)
}

func copyTree(root *os.Root, src fs.FS, from, to string) error {
	return fs.WalkDir(src, from, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported file %s", name)
		}
		return copyFile(root, src, name, path.Join(to, strings.TrimPrefix(name, from+"/")))
	})
}

type family struct {
	Repo     string
	Revision string
	Files    map[string]string
}

func fonts(ctx context.Context, root *os.Root, fetch bool) error {
	var lock map[string]family
	if err := readJSON(root.FS(), "publishing/fonts.json", &lock); err != nil {
		return err
	}
	if len(lock) != 2 {
		return fmt.Errorf("missing typeface")
	}
	familyID := regexp.MustCompile(`^source-(sans|code-pro)$`)
	revision := regexp.MustCompile(`^[a-f0-9]{40}$`)
	fontName := regexp.MustCompile(`^Source(Sans3|CodePro)-([A-Za-z]+\.otf(\.woff2)?|LICENSE\.md)$`)
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, f := range lock {
		if !familyID.MatchString(f.Repo) || !revision.MatchString(f.Revision) || len(f.Files) == 0 {
			return fmt.Errorf("invalid font lock")
		}
		for name, digest := range f.Files {
			if !fontName.MatchString(name) {
				return fmt.Errorf("unknown font file %q", name)
			}
			dest := fontDir + "/" + name
			data, err := root.ReadFile(dest)
			if err == nil && fmt.Sprintf("%x", sha256.Sum256(data)) == digest {
				continue
			}
			if !fetch {
				return fmt.Errorf("missing or changed font %s", name)
			}
			source := "OTF/" + name
			switch path.Ext(name) {
			case ".md":
				source = "LICENSE.md"
			case ".woff2":
				source = "WOFF2/" + source
			}
			remote := "https://raw.githubusercontent.com/adobe-fonts/" + f.Repo + "/" + f.Revision + "/" + source
			if err = download(ctx, root, &client, remote, dest, digest); err != nil {
				return err
			}
		}
	}
	return nil
}

func download(ctx context.Context, root *os.Root, client *http.Client, remote, dest, digest string) (err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, remote, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("font %q: %s", remote, resp.Status)
	}
	const size = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, size+1))
	if err != nil {
		return err
	}
	if len(data) > size || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		return fmt.Errorf("invalid font digest for %s", dest)
	}
	return write(root, dest, data)
}

// Only append complete fragments. Conversion has no I/O failure path.
type fragments []string

func (f *fragments) add(part string) {
	*f = append(*f, part)
}
func (f fragments) String() string {
	return strings.Join(f, "")
}
