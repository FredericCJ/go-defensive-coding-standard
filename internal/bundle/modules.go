// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/mod/module"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

const (
	project   = "github.com/FredericCJ/go-defensive-coding-standard/v4"
	compiler  = "1.27.5"
	goLicense = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
)

type pin struct {
	Version, Sum, License string
	Files                 map[string]string
}

type moduleInfo struct {
	pin
	dir      string
	indirect bool
}

// readModules includes test and build dependencies, even when their source
// was not downloaded. Go may omit sums for those modules in a tidy go.sum.
// The reviewed inventory supplies these hashes without modifying the checkout.
func (r *release) readModules(ctx context.Context) error {
	raw, err := host.Capture(ctx, "go", "list", "-mod=readonly", "-m", "-json", "all")
	if err != nil {
		return err
	}
	return r.matchModules(raw)
}

func (r *release) matchModules(raw []byte) error {
	var lock struct {
		Copyright string `json:"SPDX-FileCopyrightText"`
		License   string `json:"SPDX-License-Identifier"`
		Modules   map[string]pin
	}
	if err := contract.Decode(r.files["publishing/modules.json"].data, &lock); err != nil {
		return err
	}
	r.modules = make(map[string]moduleInfo)
	decoder := json.NewDecoder(bytes.NewReader(raw))
	mainFound := false
	for {
		var listed struct {
			Path, Version, Sum, Dir string
			Main, Indirect          bool
			Replace                 json.RawMessage
		}
		err := decoder.Decode(&listed)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if len(listed.Replace) != 0 {
			return fmt.Errorf("module replacement %s", listed.Path)
		}
		if listed.Main {
			if listed.Path != project || mainFound {
				return errors.New("unexpected main module")
			}
			mainFound = true
			continue
		}
		name := listed.Path
		locked, ok := lock.Modules[name]
		if !ok || locked.Version != listed.Version || (listed.Sum != "" && listed.Sum != locked.Sum) {
			return fmt.Errorf("unreviewed dependency %s@%s", name, listed.Version)
		}
		if err = module.Check(name, locked.Version); err != nil {
			return err
		}
		sum, err := base64.StdEncoding.Strict().DecodeString(strings.TrimPrefix(locked.Sum, "h1:"))
		if err != nil || len(sum) != 32 || !strings.HasPrefix(locked.Sum, "h1:") || locked.License == "" || len(locked.Files) == 0 {
			return fmt.Errorf("invalid module metadata %s", name)
		}
		r.modules[name] = moduleInfo{pin: locked, dir: listed.Dir, indirect: listed.Indirect}
		delete(lock.Modules, name)
	}
	if !mainFound || len(lock.Modules) > 0 || len(r.modules) == 0 {
		return fmt.Errorf("module inventory mismatch, stale entries %v", sorted(lock.Modules))
	}
	return nil
}

func (r *release) checkExecutable(name string, data []byte) ([]string, error) {
	info, err := buildinfo.Read(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	settings := map[string]string{}
	for _, item := range info.Settings {
		settings[item.Key] = item.Value
	}
	if info.GoVersion != "go"+compiler || info.Path != project+"/cmd/"+name || info.Main.Path != project || info.Main.Replace != nil || len(info.Deps) == 0 {
		return nil, fmt.Errorf("unexpected Go build for %s", name)
	}
	for k, v := range map[string]string{"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "-trimpath": "true", "-buildmode": "exe"} {
		if settings[k] != v {
			return nil, fmt.Errorf("unexpected %s in %s", k, name)
		}
	}
	deps := map[string]bool{}
	for _, dep := range info.Deps {
		mod, ok := r.modules[dep.Path]
		if !ok || mod.dir == "" || dep.Replace != nil || dep.Sum != mod.Sum || dep.Version != mod.Version || deps[dep.Path] {
			return nil, fmt.Errorf("unverified dependency %s in %s", dep.Path, name)
		}
		deps[dep.Path] = true
	}
	return sorted(deps), nil
}

// Include verbatim license and notice files for each statically linked module.
// The Go distribution's license is identical on both supported host toolchains.
func (r *release) notices(ctx context.Context) error {
	dir, err := host.Capture(ctx, "go", "env", "GOROOT")
	if err != nil {
		return err
	}
	if err = r.include("Go", strings.TrimSpace(string(dir)), map[string]string{"LICENSE": goLicense}); err != nil {
		return err
	}
	included := map[string]bool{}
	for _, deps := range r.linked {
		for _, name := range deps {
			if included[name] {
				continue
			}
			mod := r.modules[name]
			if err = r.include(name, mod.dir, mod.Files); err != nil {
				return err
			}
			included[name] = true
		}
	}
	return nil
}

func (r *release) include(moduleName, dir string, expected map[string]string) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	for name, sum := range expected {
		if name != "LICENSE" && name != "COPYING" && name != "NOTICE" {
			return fmt.Errorf("unexpected notice %q", name)
		}
		data, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		if host.Sum(data) != sum {
			return fmt.Errorf("incorrect %s for %s", name, moduleName)
		}
		key := "THIRD-PARTY/" + moduleName + "/" + name
		if _, exists := r.files[key]; exists {
			return fmt.Errorf("conflicting file %s", key)
		}
		r.files[key] = file{data: data}
		r.group("conformity")[key] = key
	}
	return nil
}
