// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

type asset struct {
	url, name, digest, member, executable string
}

// Setup verifies the archived distribution and the extracted executable.
// The optional historical reference PDF is only needed by review jobs.
func Setup(ctx context.Context, review bool) error {
	const github = "https://github.com/"
	assets := []asset{
		{github + "typst/typst/releases/download/v0.15.1/typst-x86_64-unknown-linux-musl.tar.xz", "build/bin/typst", "a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c", "typst-x86_64-unknown-linux-musl/typst", "29273eaa04f6d00edd0c2bec578f565fc9c65be856bfbffc894567c68ed0b237"},
		{github + "gohugoio/hugo/releases/download/v0.154.5/hugo_0.154.5_linux-amd64.tar.gz", "build/bin/hugo", "99b2f2f3db3e65bbbdb5840bc5158e271975b17d152904bb750ebae3c2a2aecc", "hugo", "c4bff3e4721634df8d248bc3a01d6ec36ac47b529a05c19b39fad3db385f38fa"},
		{url: "https://spdx.org/schema/3.0.1/spdx-json-schema.json", name: "build/spdx.schema.json", digest: "582c64e809d5b3ef9bd0c4de13a32391b47b0284a3e8d199569fb96f649234b1"},
	}
	if review {
		assets = append(assets, asset{url: repo + "/releases/download/v3.0.0/gdcs-3.0.0.pdf", name: "build/previous.pdf", digest: "3a5802dbab7806307c60f0a6f61b2dd0d2e3080f96f12dfc815b69f9e7da1e17"})
	}
	for _, tool := range assets {
		if err := tool.install(ctx); err != nil {
			return fmt.Errorf("setup %s: %w", tool.name, err)
		}
	}
	return Run(ctx, "fonts")
}

func (a asset) install(ctx context.Context) (err error) {
	want := a.digest
	if a.member != "" {
		want = a.executable
	}
	if b, readErr := host.Read(a.name); readErr == nil && host.Sum(b) == want {
		return nil
	}
	var data []byte
	for range 3 {
		data, err = a.fetch(ctx)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	if err != nil {
		return err
	}
	if host.Sum(data) != a.digest {
		return errors.New("unexpected download digest")
	}
	if a.member == "" {
		return host.Write(a.name, data)
	}
	const archive = "build/tool.tgz"
	if err = host.Write(archive, data); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(archive)) }()
	mode := "-xzOf"
	if strings.HasSuffix(a.url, ".xz") {
		mode = "-xJOf"
	}
	raw, err := host.Capture(ctx, "tar", mode, archive, "--", a.member)
	if err != nil {
		return err
	}
	if host.Sum(raw) != want {
		return errors.New("unexpected tool identity")
	}
	if err = host.Write(a.name, raw); err != nil {
		return err
	}
	root, err := os.OpenRoot("build/bin")
	if err != nil {
		return err
	}
	return errors.Join(root.Chmod(filepath.Base(a.name), 0o700), root.Close())
}

func (a asset) fetch(ctx context.Context) (data []byte, err error) {
	client := http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode != http.StatusOK || resp.Request.URL.Scheme != "https" {
		return nil, fmt.Errorf("download status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}
