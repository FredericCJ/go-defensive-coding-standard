// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package study

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

const databaseLimit = 64 << 20

func archive(ctx context.Context) (data []byte, err error) {
	if name := os.Getenv("GDCS_DB_ZIP"); name != "" {
		parent, path := filepath.Split(filepath.Clean(name))
		if !filepath.IsAbs(name) {
			return nil, errors.New("GDCS_DB_ZIP must be absolute")
		}
		root, openErr := os.OpenRoot(parent)
		if openErr != nil {
			return nil, openErr
		}
		defer func() { err = errors.Join(err, root.Close()) }()
		f, openErr := root.Open(path)
		if openErr != nil {
			return nil, openErr
		}
		defer func() { err = errors.Join(err, f.Close()) }()
		return io.ReadAll(io.LimitReader(f, databaseLimit+1))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://vuln.go.dev/vulndb.zip", nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if res.StatusCode != http.StatusOK || res.Request.URL.Scheme != "https" {
		return nil, fmt.Errorf("database download: %s", res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, databaseLimit+1))
}

func extract(root *os.Root, file *zip.File) (err error) {
	if !file.Mode().IsRegular() || !filepath.IsLocal(file.Name) {
		return errors.New("invalid database archive member")
	}
	if err = root.MkdirAll(filepath.Dir(file.Name), 0o755); err != nil {
		return err
	}
	f, err := file.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	dest, err := root.OpenFile(file.Name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dest.Close()) }()
	n, err := io.Copy(dest, io.LimitReader(f, 16<<20+1))
	if err != nil {
		return err
	}
	if n < 0 || n > 16<<20 || uint64(n) != file.UncompressedSize64 {
		return errors.New("invalid expanded size")
	}
	return nil
}

func unpack(dir string, data []byte) (err error) {
	if len(data) > databaseLimit {
		return errors.New("oversized vulnerability database")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	// The public database is read by an unrelated unprivileged container UID.
	if err = root.Chmod(".", 0o755); err != nil {
		return err
	}
	remaining := uint64(512 << 20)
	for _, file := range zr.File {
		if file.FileInfo().IsDir() {
			continue
		}
		if file.UncompressedSize64 > remaining || file.UncompressedSize64 > 16<<20 {
			return errors.New("database exceeds extraction budget")
		}
		remaining -= file.UncompressedSize64
		if err = extract(root, file); err != nil {
			return err
		}
	}
	return nil
}

func database(ctx context.Context, version string) (string, string, string, error) {
	dir := os.Getenv("GDCS_DB")
	var digest string
	if dir == "" {
		data, err := archive(ctx)
		if err != nil {
			return "", "", "", err
		}
		digest = host.Sum(data)
		dir = filepath.Join("build", "db-"+version)
		if err = os.MkdirAll("build", 0o750); err != nil {
			return "", "", "", err
		}
		temp, createErr := os.MkdirTemp("build", "db-stage-")
		if createErr != nil {
			return "", "", "", createErr
		}
		if err = unpack(temp, data); err != nil {
			return "", "", "", errors.Join(err, os.RemoveAll(temp))
		}
		if err = os.RemoveAll(dir); err != nil {
			return "", "", "", errors.Join(err, os.RemoveAll(temp))
		}
		if err = os.Rename(temp, dir); err != nil {
			return "", "", "", errors.Join(err, os.RemoveAll(temp))
		}
	}
	full, err := filepath.Abs(dir)
	if err != nil || strings.ContainsAny(full, ",:\n\r") {
		return "", "", "", errors.New("invalid database directory")
	}
	root, err := os.OpenRoot(full)
	if err != nil {
		return "", "", "", err
	}
	data, err := root.ReadFile("index/db.json")
	err = errors.Join(err, root.Close())
	if err != nil {
		return "", "", "", err
	}
	var db struct {
		Modified time.Time `json:"modified"`
	}
	if err = contract.Decode(data, &db); err != nil || db.Modified.IsZero() {
		return "", "", "", errors.New("invalid database timestamp")
	}
	return full, digest, db.Modified.Format(time.RFC3339), nil
}
