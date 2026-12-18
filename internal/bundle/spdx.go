// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/mod/modfile"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

const repository = "https://github.com/FredericCJ/go-defensive-coding-standard"

type node map[string]any

type graph struct {
	namespace       string
	nodes           []node
	ids             []string
	licenses, files map[string]string
}

func (g *graph) add(kind, key string, fields node) string {
	if key == "" {
		key = fmt.Sprintf("item-%d", len(g.nodes))
	}
	id := g.namespace + key
	fields["spdxId"] = id
	fields["type"] = kind
	fields["creationInfo"] = "_:creation"
	g.nodes = append(g.nodes, fields)
	g.ids = append(g.ids, id)
	return id
}

func (g *graph) link(from, relation string, to ...string) {
	if len(to) > 0 {
		g.add("Relationship", "", node{"from": from, "relationshipType": relation, "to": to})
	}
}

func (g *graph) declare(subject, expression string) {
	if g.licenses[expression] == "" {
		g.licenses[expression] = g.add("simplelicensing_LicenseExpression", "", node{"simplelicensing_licenseExpression": expression})
	}
	g.link(subject, "hasDeclaredLicense", g.licenses[expression])
}

func digest(sum string) []node {
	return []node{{"type": "Hash", "algorithm": "sha256", "hashValue": sum}}
}

func (r *release) inventory() ([]byte, error) {
	g := graph{namespace: repository + "/commit/" + r.commit + "#", licenses: map[string]string{}, files: map[string]string{}}
	g.nodes = []node{{"@id": "_:creation", "type": "CreationInfo", "specVersion": "3.0.1", "created": r.stamp.Format(time.RFC3339), "createdBy": []string{g.namespace + "owner"}}}
	owner := g.add("Person", "owner", node{"name": "FredericCJ"})
	pkg := g.add("software_Package", "gdcs", node{"name": "Go Defensive Coding Standard", "software_packageVersion": r.version, "software_homePage": repository, "software_sourceInfo": "Git commit " + r.commit, "originatedBy": []string{owner}})
	g.declare(pkg, "MPL-2.0")
	r.fileGraph(&g, pkg)
	if err := r.classroomGraph(&g, pkg); err != nil {
		return nil, err
	}
	if err := r.toolGraph(&g, pkg); err != nil {
		return nil, err
	}
	if err := r.moduleGraph(&g, pkg); err != nil {
		return nil, err
	}
	profiles := []string{"core", "software", "simpleLicensing"}
	sbom := g.add("software_Sbom", "sbom", node{
		"name": "gdcs-" + r.version, "rootElement": []string{pkg}, "profileConformance": profiles, "software_sbomType": []string{"source", "build"},
		"comment": "Includes tracked source, release payloads and the Go module build list. Go module hashes use the h1 canonical tree algorithm. Static links come from each executable's build information. Fonts and third-party code retain their licenses. Test images and external build tools are referenced separately. Excludes this inventory, its checksum manifest and host-only preview utilities.",
		"element": slices.Clone(g.ids),
	})
	g.add("SpdxDocument", "document", node{"rootElement": []string{sbom}, "profileConformance": profiles, "element": slices.Clone(g.ids)})
	doc := node{"@context": "https://spdx.org/rdf/3.0.1/spdx-context.jsonld", "@graph": g.nodes}
	schema, err := host.Read("build/spdx.schema.json")
	if err != nil {
		return nil, err
	}
	// The pinned SPDX schema repeats extension and prop_Element_extension,
	// each with identical definitions. Normalize only these reviewed input
	// bytes before using the strict decoder. The inventory stays untouched.
	if host.Sum(schema) != "582c64e809d5b3ef9bd0c4de13a32391b47b0284a3e8d199569fb96f649234b1" {
		return nil, fmt.Errorf("unrecognized SPDX 3.0.1 schema")
	}
	var value any
	if err = json.Unmarshal(schema, &value); err != nil {
		return nil, err
	}
	schema, err = json.Marshal(value)
	if err != nil {
		return nil, err
	}
	// RE2 expresses the IRI negative lookahead using JSON Schema negation.
	schema = bytes.Replace(schema, []byte(`"pattern":"^(?!_:).+:.+"`), []byte(`"pattern":"^.+:.+","not":{"pattern":"^_:"}`), 1)
	if err = contract.Validate(schema, doc); err != nil {
		return nil, fmt.Errorf("SPDX 3.0.1: %w", err)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func (g *graph) addFile(name string, data []byte) string {
	return g.add("software_File", "", node{"name": name, "software_fileKind": "file", "verifiedUsing": digest(host.Sum(data))})
}

func (r *release) fileGraph(g *graph, pkg string) {
	for _, key := range sorted(r.files) {
		g.files[key] = g.addFile(key, r.files[key].data)
		if strings.HasPrefix(key, "dist/") {
			g.link(pkg, "hasDistributionArtifact", g.files[key])
		}
	}
	for _, key := range sorted(r.archives) {
		list := r.archives[key]
		var ids []string
		for _, name := range sorted(list) {
			origin := list[name]
			id := g.files[origin]
			if name != origin {
				alias := g.addFile(key+"!/"+name, r.files[origin].data)
				g.link(id, "copiedTo", alias)
				id = alias
			}
			ids = append(ids, id)
		}
		g.link(g.files[key], "contains", ids...)
		if key == "dist/gdcs-"+r.version+"-source.tar.gz" {
			g.link(pkg, "contains", ids...)
		}
	}
	g.link(pkg, "hasDependencyManifest", g.files["go.mod"], g.files["go.sum"], g.files["publishing/modules.json"])
}

// The standalone exercises do not appear in the root module's build list.
// A new dependency in a lab must never bypass the reviewed inventory.
func (r *release) classroomGraph(g *graph, pkg string) error {
	const prefix = "classroom/testdata/"
	var labs []string
	for _, name := range sorted(r.files) {
		if !strings.HasPrefix(name, "classroom/") || !strings.HasSuffix(name, "/go.mod") {
			continue
		}
		lab := strings.TrimSuffix(strings.TrimPrefix(name, prefix), "/go.mod")
		m, err := modfile.Parse(name, r.files[name].data, nil)
		if err != nil {
			return err
		}
		if m.Module == nil || m.Module.Mod.Path != "example.org/gdcs/classroom/"+lab || m.Go == nil || m.Go.Version != "1.26.0" ||
			len(m.Require)+len(m.Replace)+len(m.Tool) != 0 || m.Toolchain != nil {
			return fmt.Errorf("unexpected classroom module or dependency in %s", name)
		}
		id := g.add("software_Package", "", node{"name": m.Module.Mod.Path, "software_packageVersion": r.version})
		g.declare(id, "MPL-2.0")
		g.link(id, "hasDependencyManifest", g.files[name])
		g.link(pkg, "contains", id)
		labs = append(labs, lab)
	}
	if !slices.Equal(labs, []string{"assignments", "files", "grades", "reservations", "telemetry"}) {
		return fmt.Errorf("unexpected lab inventory %v", labs)
	}
	return nil
}

func (r *release) moduleGraph(g *graph, pkg string) error {
	ids := map[string]string{}
	for _, name := range sorted(r.modules) {
		mod := r.modules[name]
		scope := "Direct"
		if mod.indirect {
			scope = "Indirect"
		}
		hash, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(mod.Sum, "h1:"))
		if err != nil {
			return err
		}
		id := g.add("software_Package", "", node{
			"name": name, "software_packageVersion": mod.Version, "software_packageUrl": "pkg:golang/" + name + "@" + mod.Version,
			"software_sourceInfo": scope + " Go module. Canonical tree hash " + mod.Sum, "verifiedUsing": digest(hex.EncodeToString(hash)),
		})
		ids[name] = id
		g.declare(id, mod.License)
		g.link(pkg, "dependsOn", id)
		for _, notice := range sorted(mod.Files) {
			if fileID := g.files["THIRD-PARTY/"+name+"/"+notice]; fileID != "" {
				g.link(id, "hasDocumentation", fileID)
			}
		}
	}
	std := g.add("software_Package", "", node{"name": "Go standard library and runtime", "software_packageVersion": compiler, "software_homePage": "https://go.dev/"})
	g.declare(std, "BSD-3-Clause")
	g.link(std, "hasDocumentation", g.files["THIRD-PARTY/Go/LICENSE"])
	for _, binary := range sorted(r.linked) {
		links := []string{std}
		for _, dep := range r.linked[binary] {
			links = append(links, ids[dep])
		}
		g.link(g.files[binary], "hasStaticLink", links...)
	}
	return nil
}
