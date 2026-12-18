// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package bundle builds reproducible GDCS archives, executables and SPDX inventories.
package bundle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/benchmark"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/lineage"
)

type file struct {
	data       []byte
	executable bool
}

// Members map archive paths to the source or generated artifact inventoried
// under the same digest. The kit renames its Docker context and binaries.
type members map[string]string

type release struct {
	version, commit string
	stamp           time.Time
	files           map[string]file
	archives        map[string]members
	modules         map[string]moduleInfo
	linked          map[string][]string
}

func reproduce(ctx context.Context) (err error) {
	dir, err := os.MkdirTemp("", "gdcs-rebuild-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	cmd := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false")
	cmd.Args = append(cmd.Args, "-o", dir, "./cmd/gdcs", "./cmd/gdcscheck")
	cmd.WaitDelay = 3 * time.Second
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOFLAGS=")
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return err
	}
	output, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, output.Close()) }()
	for _, name := range []string{"gdcs", "gdcscheck"} {
		fresh, readErr := output.ReadFile(name)
		if readErr != nil {
			return readErr
		}
		staged, readErr := host.Read("build/kit/bin/" + name)
		if readErr != nil {
			return readErr
		}
		if !bytes.Equal(fresh, staged) {
			return fmt.Errorf("staged %s differs from rebuilt tool", name)
		}
	}
	return nil
}

// Run assembles all artifacts in memory before replacing the distribution.
// An unsuccessful build can never produce a new final checksum manifest.
func Run(ctx context.Context) (err error) {
	if err = reproduce(ctx); err != nil {
		return err
	}
	if err = benchmark.Historical(); err != nil {
		return fmt.Errorf("validate migration comparison: %w", err)
	}
	// The Go 1.26 and 1.27 compressors produce different gzip streams for
	// the same tar data. Pin only release assembly, leaving adopters free
	// to run either supported Go toolchain.
	if runtime.Version() != "go"+compiler {
		return fmt.Errorf("compile the release bundler with Go %s", compiler)
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	r, err := load(ctx, root)
	if err != nil {
		return err
	}
	if err = r.readModules(ctx); err != nil {
		return err
	}
	if err = r.stage(ctx); err != nil {
		return err
	}
	if err = r.compress(); err != nil {
		return err
	}
	sbom, err := r.inventory()
	if err != nil {
		return err
	}
	r.files["dist/gdcs-"+r.version+".spdx.jsonld"] = file{data: sbom}
	return r.write(root)
}

func load(ctx context.Context, root *os.Root) (*release, error) {
	revision, err := host.Capture(ctx, "git", "--no-replace-objects", "log", "-1", "--format=%H %ct")
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(string(revision))
	if len(fields) != 2 || !regexp.MustCompile(`^[a-f0-9]{40}$`).MatchString(fields[0]) {
		return nil, errors.New("invalid revision")
	}
	seconds, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return nil, err
	}
	r := &release{commit: fields[0], stamp: time.Unix(seconds, 0).UTC(), files: map[string]file{}, archives: map[string]members{}, linked: map[string][]string{}}
	if _, err = host.Capture(ctx, "git", "diff", "--quiet", "--"); err != nil {
		return nil, fmt.Errorf("tracked inputs differ from index: %w", err)
	}
	raw, err := committedIndex(ctx, r.commit)
	if err != nil {
		return nil, err
	}
	for entry := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\x00"), "\x00") {
		mode, name, ok := strings.Cut(entry, "\t")
		if !ok || !valid(name) || strings.HasPrefix(name, "dist/") || strings.HasPrefix(name, "build/") || !strings.HasSuffix(mode, " 0") || (!strings.HasPrefix(mode, "100755 ") && !strings.HasPrefix(mode, "100644 ")) {
			return nil, fmt.Errorf("invalid index entry %q", entry)
		}
		var info os.FileInfo
		var data []byte
		info, err = root.Lstat(name)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("non-regular source %q", name)
		}
		data, err = root.ReadFile(name)
		if err != nil {
			return nil, err
		}
		if err = matchBlob(ctx, mode, data); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		r.files[name] = file{data: data, executable: strings.HasPrefix(mode, "100755 ")}
	}
	if err = r.checkVersion(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *release) checkVersion() error {
	var register map[string]json.RawMessage
	if err := contract.Decode(r.files["docs/directives.json"].data, &register); err != nil {
		return err
	}
	if err := json.Unmarshal(register["version"], &r.version); err != nil {
		return err
	}
	if !regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-rc\.[1-9][0-9]*)?$`).MatchString(r.version) || !bytes.Contains(r.files["CHANGELOG.md"].data, []byte("\n## ["+r.version+"] - ")) {
		return errors.New("invalid version or missing changelog")
	}
	if strings.Contains(r.version, "-rc.") {
		return nil
	}
	if err := lineage.Generate(true); err != nil {
		return err
	}
	var audit struct {
		Sources    map[string]struct{ Status string }
		Provisions []struct{ Disposition string }
	}
	if err := json.Unmarshal(r.files["standard/lineage.json"].data, &audit); err != nil {
		return err
	}
	if len(audit.Sources) == 0 || len(audit.Provisions) == 0 {
		return errors.New("missing source audit")
	}
	for name, source := range audit.Sources {
		if source.Status != "publisher-edition" && source.Status != "primary-crosscheck" {
			return fmt.Errorf("incomplete source review: %s", name)
		}
	}
	for _, item := range audit.Provisions {
		if item.Disposition == "gap" {
			return errors.New("open lineage gap")
		}
	}
	return nil
}

func (r *release) write(root *os.Root) error {
	if err := root.RemoveAll("dist"); err != nil {
		return err
	}
	var sums []string
	for _, key := range sorted(r.files) {
		if !strings.HasPrefix(key, "dist/") {
			continue
		}
		entry := r.files[key]
		if err := host.Write(key, entry.data); err != nil {
			return err
		}
		if entry.executable {
			if err := root.Chmod(key, 0o700); err != nil {
				return err
			}
		}
		sums = append(sums, host.Sum(entry.data)+"  "+path.Base(key)+"\n")
	}
	// Eight archives, three PDFs, two executables and the SPDX inventory.
	if len(sums) != 14 {
		return fmt.Errorf("unexpected asset count %d", len(sums))
	}
	return host.Write("dist/SHA256SUMS", []byte(strings.Join(sums, "")))
}

func sorted[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
