// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
)

type expectation struct {
	Language string `json:"language"`
	Bad      string `json:"bad"`
	Good     string `json:"good"`
	Pair     string `json:"pair_sha256"`
	Probe    string `json:"probe_sha256,omitempty"`
}

type illustrationProbes struct {
	Contracts map[string]json.RawMessage `json:"contracts"`
	Panics    map[string]string          `json:"expected_panics"`
}

func expectedChecks(t *testing.T, id string, raw json.RawMessage, probes illustrationProbes) expectation {
	t.Helper()
	var item pair
	if err := contract.Decode(raw, &item); err != nil {
		t.Fatal(id, err)
	}
	row := expectation{Language: item.Language, Pair: fmt.Sprintf("%x", sha256.Sum256(raw))}
	switch item.Language {
	case "text", "diff":
		row.Bad, row.Good = "record:encoding", "record:encoding"
	case "ini", "yaml", "toml", "json", "gomod", "sh":
		row.Bad, row.Good = "record:syntax", "record:syntax"
	case "go":
		row.Bad, row.Good = "compile", "gofmt+compile"
		if item.Bad.Reject != "" {
			row.Bad = "reject: " + item.Bad.Reject
		}
		if item.Good.Reject != "" {
			t.Fatalf("%s rejects positive example", id)
		}
	default:
		t.Fatalf("%s unsupported language %q", id, item.Language)
	}
	if probe, ok := probes.Contracts[id]; ok {
		if row.Bad != "compile" || id == "ERR-06" {
			t.Fatalf("%s unexpected contrast", id)
		}
		row.Probe = fmt.Sprintf("%x", sha256.Sum256(probe))
		if message := probes.Panics[id]; message != "" {
			row.Bad += "+panic: " + message
		} else {
			row.Bad += "+false"
		}
		row.Good += "+true"
		delete(probes.Panics, id)
		delete(probes.Contracts, id)
	}
	switch id {
	case "ERR-06":
		row.Bad += "+TestContract(fail: typed nil escaped)"
		row.Good += "+TestContract(pass)"
	case "RES-05":
		row.Good += "+TestRowsIllustration(separate)"
	}
	return row
}

// TestExampleChecks detects changes to the inputs and expectations of the
// illustration tests. The ledger does not certify their results or semantics.
func TestExampleChecks(t *testing.T) {
	src := os.DirFS("../..")
	var ledger struct {
		Copyright string                 `json:"SPDX-FileCopyrightText"`
		License   string                 `json:"SPDX-License-Identifier"`
		Scope     string                 `json:"scope"`
		Oracles   map[string]string      `json:"oracle_sha256"`
		Examples  map[string]expectation `json:"examples"`
	}
	if err := readJSON(src, "docs/example-checks.json", &ledger); err != nil {
		t.Fatal(err)
	}
	oracles := make(map[string]string)
	for _, name := range []string{"internal/records/records.go", "internal/trials/examples.go", "internal/trials/rows_test.go", "internal/trials/testdata/illustrations.json"} {
		data, err := fs.ReadFile(src, name)
		if err != nil {
			t.Fatal(err)
		}
		oracles[name] = fmt.Sprintf("%x", sha256.Sum256(data))
	}
	if !maps.Equal(oracles, ledger.Oracles) {
		t.Errorf("illustration oracles changed: %v", oracles)
	}
	var probes illustrationProbes
	if err := readJSON(src, "internal/trials/testdata/illustrations.json", &probes); err != nil {
		t.Fatal(err)
	}
	registerBook, err := register(src)
	if err != nil {
		t.Fatal(err)
	}
	chapters, err := fs.Glob(src, "standard/illustrations/*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range chapters {
		var chapterPairs map[string]json.RawMessage
		if err = readJSON(src, path, &chapterPairs); err != nil {
			t.Fatal(err)
		}
		for id, raw := range chapterPairs {
			if _, ok := registerBook.Position[id]; !ok {
				t.Errorf("unregistered or duplicate pair %s", id)
			}
			current := expectedChecks(t, id, raw, probes)
			if current != ledger.Examples[id] {
				t.Errorf("%s expects %+v, found %+v", id, ledger.Examples[id], current)
			}
			delete(registerBook.Position, id)
			delete(ledger.Examples, id)
		}
	}
	if len(registerBook.Position)+len(ledger.Examples)+len(probes.Contracts)+len(probes.Panics) != 0 {
		t.Fatal("unmatched directives, checks or behavioral probes")
	}
}
