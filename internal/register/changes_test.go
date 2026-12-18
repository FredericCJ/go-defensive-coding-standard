// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package register

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"go.yaml.in/yaml/v3"
)

func changeField(t *testing.T, node *yaml.Node, key string) *yaml.Node {
	t.Helper()
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == key {
				return node.Content[i+1]
			}
		}
	}
	t.Fatalf("missing register field %q at line %d", key, node.Line)
	return nil
}

// Undo the declared field edits in publication order. The reconstructed
// register must match the exact docs/directives.json from the signed v4.0.0
// tag, even in a source distribution without Git history.
func TestV5Changes(t *testing.T) {
	const baseline = "6b4f1b5ce3d15b62aacf3c000eca27bf2d55cdccff5fdf99f4d84804f6e67aa7"
	root := checkout(t)
	raw, err := readInput(root, "docs/changes-v5.json")
	if err != nil {
		t.Fatal(err)
	}
	var inventory struct {
		Owner        string            `json:"SPDX-FileCopyrightText"`
		License      string            `json:"SPDX-License-Identifier"`
		Baseline     string            `json:"baseline"`
		BaselineHash string            `json:"baseline_sha256"`
		Target       string            `json:"target"`
		TargetHash   string            `json:"target_sha256"`
		Added        map[string]string `json:"added_batteries"`
		Directives   []struct {
			Additional []string `json:"additional_tests"`
			ID, Status string
			Changes    map[string]struct{ Before, After string }
		}
	}
	if err = contract.Decode(raw, &inventory); err != nil {
		t.Fatal(err)
	}
	current, err := readInput(root, "docs/directives.json")
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Baseline != "4.0.0" || inventory.BaselineHash != baseline || inventory.TargetHash != checkio.Sum(current) {
		t.Fatal("wrong register fingerprints")
	}
	var document yaml.Node
	if err = contract.YAML(current, &document); err != nil {
		t.Fatal(err)
	}
	registerNode := document.Content[0]
	version := changeField(t, registerNode, "version")
	rows := changeField(t, registerNode, "directives").Content
	if version.Value != inventory.Target || len(rows) != len(inventory.Directives) {
		t.Fatal("wrong target edition or missing directives")
	}
	version.Value = inventory.Baseline
	batteries := changeField(t, registerNode, "batteries")
	if len(inventory.Added) == 0 || len(inventory.Added) > len(batteries.Content)/2 {
		t.Fatal("invalid battery additions")
	}
	for range len(inventory.Added) {
		n := len(batteries.Content)
		k := batteries.Content[n-2].Value
		if inventory.Added[k] != batteries.Content[n-1].Value {
			t.Fatal("changed study definition", k)
		}
		batteries.Content = batteries.Content[:n-2]
	}
	for i, row := range rows {
		entry := inventory.Directives[i]
		status := "unchanged"
		if len(entry.Changes) > 0 {
			status = "revised"
		}
		id := changeField(t, row, "id").Value
		if entry.ID != id || entry.Status != status || entry.Changes == nil {
			t.Fatalf("expected %s with status %q and a change map", id, status)
		}
		tests := changeField(t, row, "tests")
		n := len(tests.Content) - len(entry.Additional)
		if n < 1 || len(entry.Additional) == 0 {
			t.Fatal("missing study references", id)
		}
		for j, key := range entry.Additional {
			if inventory.Added[key] == "" || tests.Content[n+j].Value != key {
				t.Fatal("changed test link", id, key)
			}
		}
		tests.Content = tests.Content[:n]
		for key, edit := range entry.Changes {
			field := changeField(t, row, key)
			if key == "id" || field.ShortTag() != "!!str" || field.Value != edit.After || edit.Before == edit.After {
				t.Fatalf("invalid change to %s %s", id, key)
			}
			field.Value = edit.Before
		}
	}
	compact, err := orderedJSON(nil, registerNode)
	if err != nil {
		t.Fatal(err)
	}
	var prior bytes.Buffer
	if err = json.Indent(&prior, compact, "", "  "); err != nil {
		t.Fatal(err)
	}
	if checkio.Sum(append(prior.Bytes(), '\n')) != baseline {
		t.Fatal("reversing the inventory did not reproduce the signed v4 register")
	}
}
