// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func publishedSchema(t *testing.T, file string) *jsonschema.Schema {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", "docs", file))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	schema, err := compiler.Compile(path)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func validateWire(t *testing.T, schema *jsonschema.Schema, v object) error {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var wire any
	if err = json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	return schema.Validate(wire)
}

// TestPacketSchema checks shared structural requirements. The conformity
// battery signs and evaluates these same five mutations under a full scope.
func TestPacketSchema(t *testing.T) {
	schema := publishedSchema(t, "evidence.schema.json")
	digest := strings.Repeat("0", 64)
	p := proof{
		subject: object{"revision": strings.Repeat("0", 40), "manifest": digest, "policy": digest, "subject": digest, "standard": "5.0.0",
			"go": "1.26.12", "target": "linux/amd64", "cgo": "1", "tags": "", "modules": object{".": "1.26.0"}, "tools": object{}, "inputs": object{}},
		records: object{}, work: object{"file": "measurement.json", "sha256": digest, "runner": runnerID},
		trace: object{"owner": "Ada", "module": ".", "symbol": "Read", "verification": "TestLimit", "evidence": "NAM-01"},
	}
	record := object{"decision": "verified", "owner": "Ada", "reviewer": "Bob", "date": "2026-12-15", "expires": "2027-03-16", "reason": "reviewed",
		"file": "review.txt", "sha256": digest}
	p.records["NAM-01"] = record
	if err := validateWire(t, schema, p.packet()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range packetVariants() {
		packet := p.packet()
		if tc.record != nil {
			packet["records"] = object{"NAM-01": modified(record, tc.record)}
		} else {
			packet["trace"] = object{"REQ-17": tc.links(p.trace)}
		}
		if err := validateWire(t, schema, packet); err == nil {
			t.Errorf("schema accepted %s", tc.diagnostic)
		}
	}
}

func TestScheduledMeasurementSchema(t *testing.T) {
	project := publishedSchema(t, "project.schema.json")
	schema := publishedSchema(t, "evidence.schema.json#/$defs/measurement")
	data, err := os.ReadFile("../../docs/project.example.json")
	if err != nil {
		t.Fatal(err)
	}
	var sample object
	if err = json.Unmarshal(data, &sample); err != nil {
		t.Fatal(err)
	}
	if err = validateWire(t, project, sample); err != nil {
		t.Fatal(err)
	}
	p := proof{}
	digest := strings.Repeat("0", 64)
	p.subject = object{"revision": strings.Repeat("0", 40), "manifest": digest, "policy": digest, "subject": digest, "standard": "5.0.0",
		"go": "1.26.12", "target": "linux/amd64", "cgo": "1", "tags": "", "modules": object{".": "1.26.0"}, "tools": object{}, "inputs": object{}}
	for i := range 10 {
		p.launches = append(p.launches, object{"id": strconv.Itoa(i), "job": "job", "started": "2026-01-01T00:0" + strconv.Itoa(i) + ":00Z",
			"outcome": "completed", "input": digest, "phases": phases(), "ledger": object{}})
	}
	input := object{"runner": runnerID, "workload": "ingest", "load": "sample", "trials": p.launches, "context": p.subject,
		"environment": object{"hardware": "probe", "runtime": "Go", "isolation": "mock", "sampling": "phase", "arrival": "closed", "concurrency": 4}}
	if err = validateWire(t, schema, input); err != nil {
		t.Fatal(err)
	}
	first := p.launches[0]
	first["outcome"] = "aborted"
	if err = validateWire(t, schema, input); err == nil {
		t.Fatal("accepted inconsistent aborted launch")
	}
	delete(first, "phases")
	delete(first, "ledger")
	if err = validateWire(t, schema, input); err == nil {
		t.Fatal("accepted aborted launch without reason")
	}
	first["reason"] = "supervisor reported termination"
	if err = validateWire(t, schema, input); err != nil {
		t.Fatal(err)
	}
}
