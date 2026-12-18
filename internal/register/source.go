// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package register validates the authored GDCS data and renders its shared
// Markdown, CSV and JSON exports without executing examples.
package register

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"go.yaml.in/yaml/v3"
)

type source struct {
	data  []byte
	order map[string][]string
}

// readSource preserves the reviewed mapping order. Re-encoding via a Go map
// would reorder chapters and change signed publication input digests.
func readSource(data []byte) (source, error) {
	var doc yaml.Node
	if err := contract.YAML(data, &doc); err != nil {
		return source{}, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return source{}, errors.New("expected a YAML mapping")
	}
	root := doc.Content[0]
	order := make(map[string][]string)
	for i := 0; i < len(root.Content); i += 2 {
		key, child := root.Content[i].Value, root.Content[i+1]
		if child.Kind == yaml.MappingNode {
			for j := 0; j < len(child.Content); j += 2 {
				order[key] = append(order[key], child.Content[j].Value)
			}
		}
	}
	compact, err := orderedJSON(nil, root)
	if err != nil {
		return source{}, err
	}
	var indented bytes.Buffer
	if err = json.Indent(&indented, compact, "", "  "); err != nil {
		return source{}, err
	}
	return source{data: append(indented.Bytes(), '\n'), order: order}, nil
}

// The caller has already checked depth, unique string keys and alias policy.
// Use only JSON scalar types so accidental YAML tags cannot change the model.
func orderedJSON(dst []byte, node *yaml.Node) ([]byte, error) {
	switch node.Kind {
	case yaml.MappingNode, yaml.SequenceNode:
		left, right := byte('['), byte(']')
		mapping := node.Kind == yaml.MappingNode
		if mapping {
			left, right = '{', '}'
		}
		dst = append(dst, left)
		for i, child := range node.Content {
			if i != 0 {
				sep := byte(',')
				if mapping && i%2 == 1 {
					sep = ':'
				}
				dst = append(dst, sep)
			}
			next, err := orderedJSON(dst, child)
			if err != nil {
				return nil, err
			}
			dst = next
		}
		return append(dst, right), nil
	case yaml.ScalarNode:
		switch node.ShortTag() {
		case "!!str", "!!bool", "!!null", "!!int", "!!float":
			var v any
			if err := node.Decode(&v); err != nil {
				return nil, err
			}
			var encoded bytes.Buffer
			encoder := json.NewEncoder(&encoded)
			encoder.SetEscapeHTML(false)
			if err := encoder.Encode(v); err != nil {
				return nil, err
			}
			return append(dst, bytes.TrimSuffix(encoded.Bytes(), []byte{'\n'})...), nil
		default:
			return nil, fmt.Errorf("unexpected YAML tag %s at line %d", node.Tag, node.Line)
		}
	case yaml.DocumentNode, yaml.AliasNode:
		return nil, fmt.Errorf("unexpected document or alias at line %d", node.Line)
	default:
		return nil, fmt.Errorf("unsupported YAML node at line %d", node.Line)
	}
}

func readInput(root *os.Root, name string) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	const maximum = 16 << 20
	data, readErr := io.ReadAll(io.LimitReader(file, maximum+1))
	if err = errors.Join(readErr, file.Close()); err != nil {
		return nil, err
	}
	if len(data) > maximum {
		return nil, fmt.Errorf("oversized register input %q", name)
	}
	return data, nil
}

func loadSource(root *os.Root, name string) (source, error) {
	data, err := readInput(root, name)
	if err != nil {
		return source{}, err
	}
	doc, err := readSource(data)
	if err != nil {
		return source{}, fmt.Errorf("%s: %w", name, err)
	}
	return doc, nil
}
