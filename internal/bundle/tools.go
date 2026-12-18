// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/resilience"
)

type tool struct{ name, version, license, source string }

func (r *release) toolGraph(g *graph, pkg string) error {
	var pins struct {
		Copyright   string `json:"SPDX-FileCopyrightText"`
		License     string `json:"SPDX-License-Identifier"`
		Go          []string
		Lint        string `json:"golangci-lint"`
		LintSum     string `json:"golangci-lint-linux-amd64-sha256"`
		Govulncheck string
		VulnSum     string `json:"govulncheck-module-sum"`
		Goimports   string
		ImportsSum  string `json:"goimports-module-sum"`
	}
	if err := contract.Decode(r.files["tools/toolchain.json"].data, &pins); err != nil {
		return err
	}
	if !slices.Contains(pins.Go, compiler) || pins.Goimports != r.modules["golang.org/x/tools"].Version || pins.ImportsSum != r.modules["golang.org/x/tools"].Sum {
		return fmt.Errorf("inconsistent tool pins")
	}
	tools := []tool{
		{"golangci-lint", pins.Lint, "GPL-3.0-only", "Linux amd64 archive SHA-256 " + pins.LintSum},
		{"golang.org/x/vuln/cmd/govulncheck", pins.Govulncheck, "BSD-3-Clause", "Go module " + pins.VulnSum},
		{"golang.org/x/tools/cmd/goimports", pins.Goimports, "BSD-3-Clause", "Go module " + pins.ImportsSum},
		{"Hugo", "0.154.5", "Apache-2.0", ""},
		{"Typst", "0.15.1", "Apache-2.0", ""},
		{"reuse", "6.3.0", "Apache-2.0 AND CC0-1.0 AND CC-BY-SA-4.0 AND GPL-3.0-or-later", ""},
	}
	for _, v := range pins.Go {
		tools = append(tools, tool{"Go", v, "BSD-3-Clause", ""})
	}
	for _, pin := range tools {
		if pin.version == "" {
			return fmt.Errorf("missing %s version", pin.name)
		}
		fields := node{"name": pin.name, "software_packageVersion": pin.version}
		if pin.source != "" {
			fields["software_sourceInfo"] = pin.source
		}
		id := g.add("software_Package", "", fields)
		g.link(pkg, "usesTool", id)
		g.declare(id, pin.license)
	}
	if err := r.images(g, pkg); err != nil {
		return err
	}
	var fonts map[string]struct {
		Repo, Revision string
		Files          map[string]string
	}
	if err := contract.Decode(r.files["publishing/fonts.json"].data, &fonts); err != nil {
		return err
	}
	for _, family := range sorted(fonts) {
		font := fonts[family]
		id := g.add("software_Package", "", node{"name": family, "software_packageVersion": font.Revision, "software_homePage": "https://github.com/adobe-fonts/" + font.Repo})
		g.declare(id, "OFL-1.1")
		for _, suffix := range volumes() {
			g.link(g.files["dist/gdcs-"+r.version+suffix+".pdf"], "contains", id)
		}
	}
	return nil
}

func (r *release) images(g *graph, pkg string) error {
	re := regexp.MustCompile(`(?m)^FROM golang:([\w.-]+)@sha256:([a-f0-9]{64})[ \n]`)
	locks := map[string]string{}
	matches := re.FindAllStringSubmatch(string(r.files["Dockerfile"].data), -1)
	for _, m := range matches {
		locks[m[1]] = m[2]
	}
	if len(matches) != 2 || len(locks) != 2 {
		return fmt.Errorf("expected two locked Go runners in Dockerfile")
	}
	for _, name := range sorted(locks) {
		id := g.add("software_Package", "", node{"name": "docker.io/library/golang", "software_packageVersion": name, "verifiedUsing": digest(locks[name])})
		g.link(pkg, "testedOn", id)
	}
	db := regexp.MustCompile(`^postgres:([\w.-]+)@sha256:([a-f0-9]{64})$`).FindStringSubmatch(resilience.PostgresImage)
	if len(db) != 3 {
		return fmt.Errorf("unlocked database study image")
	}
	id := g.add("software_Package", "", node{"name": "docker.io/library/postgres", "software_packageVersion": db[1], "verifiedUsing": digest(db[2])})
	g.link(pkg, "testedOn", id)
	return nil
}
