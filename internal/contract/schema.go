// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

// YAML reads a single unambiguous document. The standard uses string keys
// and explicit values, without anchors or implicit merges.
func YAML(data []byte, target any) error {
	reader := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := reader.Decode(&doc); err != nil {
		return err
	}
	if err := checkNode(&doc, 0); err != nil {
		return err
	}
	var extra yaml.Node
	if err := reader.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("expected a single YAML document")
	}
	if dst, ok := target.(*yaml.Node); ok {
		*dst = doc
		return nil
	}
	return doc.Decode(target)
}

func checkNode(node *yaml.Node, depth int) error {
	if depth > maxDepth || node.Kind == yaml.AliasNode || node.Anchor != "" {
		return fmt.Errorf("unsupported YAML indirection at line %d", node.Line)
	}
	var seen map[string]bool
	if node.Kind == yaml.MappingNode {
		seen = make(map[string]bool)
	}
	for i, child := range node.Content {
		if seen != nil && i%2 == 0 {
			if child.Kind != yaml.ScalarNode || child.ShortTag() != "!!str" || seen[child.Value] {
				return fmt.Errorf("duplicate or non-string key %q at line %d", child.Value, child.Line)
			}
			seen[child.Value] = true
		}
		if err := checkNode(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}

type offline struct{}

func (offline) Load(url string) (any, error) {
	return nil, fmt.Errorf("external schema unavailable: %q", url)
}

// Schema compiles a local 2020-12 schema without filesystem or network resolution.
func Schema(data []byte) (*jsonschema.Schema, error) {
	var schema any
	if err := Decode(data, &schema); err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.UseLoader(offline{})
	c.DefaultDraft(jsonschema.Draft2020)
	const uri = "https://gdcs.invalid/schema.json"
	if err := c.AddResource(uri, schema); err != nil {
		return nil, err
	}
	return c.Compile(uri)
}

// Validate checks a Go value as it will appear in the published JSON.
func Validate(schema []byte, value any) error {
	s, err := Schema(schema)
	if err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	var document any
	if err = Decode(data, &document); err != nil {
		return err
	}
	return s.Validate(document)
}
