// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package benchmark

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

func evidence(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../" + evidencePath)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRecordEncoding(t *testing.T) {
	data := evidence(t)
	for _, change := range []string{"", "null", "0, \"round\": 0"} {
		field := `"round": 0,`
		replacement := ""
		if change != "" {
			replacement = `"round": ` + change + ","
		}
		bad := bytes.Replace(data, []byte(field), []byte(replacement), 1)
		if _, err := readRecord(bad); err == nil {
			t.Errorf("accepted invalid field %q", replacement)
		}
	}
}

func TestComparisonControls(t *testing.T) {
	data := evidence(t)
	rec, err := readRecord(data)
	if err != nil {
		t.Fatal(err)
	}
	if err = validateRecord(rec); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*record)
	}{
		{"baseline", func(r *record) { r.Tag = r.Commit }},
		{"archive", func(r *record) { r.Source.SHA = r.Database }},
		{"database", func(r *record) { r.Database = "" }},
		{"toolchain", func(r *record) { delete(r.Results[0].Images[current].Tools.Toolchain, "go") }},
		{"missing version", func(r *record) { r.Results = r.Results[:1] }},
		{"duplicate version", func(r *record) { r.Results[1] = r.Results[0] }},
		{"image", func(r *record) {
			img := r.Results[0].Images
			v := img[current]
			v.ID = img[reference].ID
			img[current] = v
		}},
		{"interpreter", func(r *record) { r.Results[0].Images[reference].Tools.Interpreter.Bytes = 0 }},
		{"wrong kit", func(r *record) {
			img := r.Results[1].Images
			v := img[current]
			v.Tools.Driver.Bytes++
			img[current] = v
		}},
		{"incomplete", func(r *record) { r.Results[0].Observations = r.Results[0].Observations[:27] }},
		{"duplicate", func(r *record) { obs := r.Results[0].Observations; obs[5] = obs[4] }},
		{"misordered", func(r *record) { obs := r.Results[1].Observations; obs[0], obs[1] = obs[1], obs[0] }},
		{"round", func(r *record) { r.Results[0].Observations[1].Round = 1 }},
		{"mismatched report", func(r *record) { r.Results[0].Observations[12].Digest = r.Database }},
		{"identical wrong reports", func(r *record) {
			for i := range r.Results[0].Observations {
				r.Results[0].Observations[i].Digest = r.Database
			}
		}},
		{"cpu", func(r *record) { r.Results[1].Observations[27].CPU = -1 }},
		{"time", func(r *record) { r.Results[0].Observations[2].Elapsed = 0 }},
		{"memory", func(r *record) { r.Results[0].Observations[22].PeakRSS = 5 << 30 }},
		{"allocations", func(r *record) { r.Results[0].Allocations[0].Bytes = 0 }},
		{"allocation mode", func(r *record) { r.Results[0].Allocations[11].Mode = "native" }},
		{"missing allocation", func(r *record) { r.Results[1].Allocations = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sample, e := readRecord(data)
			if e != nil {
				t.Fatal(e)
			}
			tc.change(&sample)
			if validateRecord(sample) == nil {
				t.Error("accepted modified comparison")
			}
		})
	}
}

func TestVerifyKit(t *testing.T) {
	rec, err := readRecord(evidence(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, name := range []string{"gdcs", "gdcscheck"} {
		if err = host.Write("build/kit/bin/"+name, []byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range rec.Results {
		img := row.Images[current]
		img.Tools.Driver = artifact{4, host.Sum([]byte("gdcs"))}
		img.Tools.Analyzer = artifact{9, host.Sum([]byte("gdcscheck"))}
		row.Images[current] = img
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = host.Write(evidencePath, append(data, '\n')); err != nil {
		t.Fatal(err)
	}
	if err = Verify(); err != nil {
		t.Fatal(err)
	}
	if err = host.Write("build/kit/bin/gdcscheck", []byte("different")); err != nil {
		t.Fatal(err)
	}
	if err = Verify(); err == nil {
		t.Fatal("accepted a changed analyzer of the same size")
	}
}
