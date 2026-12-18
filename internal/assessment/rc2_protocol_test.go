// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// Exercise the post-authentication decision path. This fixture models a
// verified reviewer and deliberately makes no cryptographic assertion.
func FuzzRC2Review(f *testing.F) {
	dir := f.TempDir()
	note := []byte("Synthetic attachment")
	if err := os.WriteFile(filepath.Join(dir, "note"), note, 0o600); err != nil {
		f.Fatal(err)
	}
	cfg := Config{Modules: map[string]string{".": "1.26.0"}, Requirements: []string{"score"}}
	r := review{cfg: cfg, folder: dir, trust: Trust{Owners: []string{"author"}}}
	for i := byte(0); i < 10; i++ {
		f.Add(i, byte(0), "scope")
	}
	f.Add(byte(0), byte(1), "scope")
	f.Add(byte(1), byte(2), "scope")
	f.Add(byte(1), byte(0), "")
	f.Fuzz(func(t *testing.T, edit, linkEdit byte, scope string) {
		if len(scope) > 128 {
			return
		}
		status := "verified"
		d := directive{ID: "FMT-05", Level: "Required", Deviations: "approval-required"}
		row := object{"owner": "author", "reviewer": "peer", "date": "2020-01-01", "expires": "2099-01-01", "reason": "class exercise", "file": "note", "sha256": checkio.Sum(note)}
		dev := object{"id": "DEV-17", "scope": scope, "alternatives": "alternative", "compensation": "check", "risk": "impact"}
		// Use only printable ASCII in this bounded policy for the generated scope.
		for _, c := range scope {
			if c < 33 || c > 126 {
				return
			}
		}
		mode := edit % 10
		if mode >= 1 && mode <= 5 {
			row["deviation"] = dev
			status = "deviation"
		}
		switch mode {
		case 2:
			status = "verified"
		case 3:
			delete(dev, "risk")
		case 4:
			d.Deviations = "prohibited"
		case 5:
			dev["id"] = "17"
		case 6:
			row["reviewer"] = "AUTHOR"
		case 7:
			row["expires"] = "2021-01-01"
		case 8:
			row["sha256"] = strings.Repeat("a", 64)
		case 9:
			status = "inapplicable"
		default: // Unmodified control.
		}
		row["decision"] = status
		expected := mode == 0 || mode == 1 && scope != ""
		got, err := r.decision(t.Context(), d, row, nil, map[string]error{"peer": nil})
		if (err == nil) != expected || err == nil && got != status {
			t.Fatalf("decision %d: %s, %v", mode, got, err)
		}
		link := object{"module": ".", "symbol": "Grade", "verification": "TestGrade", "owner": "author", "evidence": d.ID}
		links := []any{link}
		switch linkEdit % 5 {
		case 1:
			links = append(links, link)
		case 2:
			link["evidence"] = json.Number("17")
		case 3:
			link["module"] = "missing"
		case 4:
			link["owner"] = "another"
		default: // Valid link.
		}
		index, err := trace(cfg, object{"score": links}, object{d.ID: row})
		// Trace checks the link and disposition only. The decision above
		// independently checks the validity of a deviation.
		if (err == nil) != (linkEdit%5 == 0 && mode != 9) || err == nil && !slices.Equal(index["."]["Grade"], []string{"score"}) {
			t.Fatalf("trace %d: %v", linkEdit, err)
		}
	})
}

func observedNumber(n int64) json.Number { return json.Number(strconv.FormatInt(n, 10)) }

// Bound a schedule independently of histogram rank. Compare compressed
// counts with nearest rank on the expanded population.
func FuzzRC2Workload(f *testing.F) {
	for _, n := range []int64{0, 1, 89, 90, 99, 100, 101, 110, 111, maxCounter} {
		f.Add(n, int64(100), int64(10), []byte{1, 1, 1, 1, 5, 255}, byte(0))
	}
	f.Add(int64(maxCounter), int64(maxCounter), int64(1), []byte{0}, byte(0))
	for i := byte(1); i <= 6; i++ {
		f.Add(int64(10), int64(10), int64(0), []byte{0, 1, 2}, i)
	}
	f.Fuzz(func(t *testing.T, observed, target, tolerance int64, samples []byte, change byte) {
		if len(samples) == 0 || len(samples) > 512 {
			return
		}
		phases, actual := object{}, object{}
		unit := "durationNs"
		if change&8 != 0 {
			unit = "operations"
		}
		for _, name := range []string{"startup", "steady", "burst", "recovery", "drain"} {
			phases[name] = object{"target": observedNumber(target), "unit": unit, "tolerance": observedNumber(tolerance)}
			actual[name] = object{unit: observedNumber(target)}
		}
		actual["burst"] = object{unit: observedNumber(observed)}
		env := object{"arrival": "open", "concurrency": json.Number("2"), "sampling": "all", "hardware": "fixture", "runtime": "go", "isolation": "test"}
		ids := []any{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
		if change&7 == 1 {
			ids[9] = ids[0]
		}
		if change&7 == 2 {
			env["concurrency"] = json.Number("0")
		}
		schedule := object{"phases": phases, "environment": env, "input": strings.Repeat("a", 64)}
		p, err := protocol(object{"schedule": schedule, "trials": json.Number("10"), "launches": ids})
		valid := change&7 != 1 && change&7 != 2 && target > 0 && target <= maxCounter && tolerance >= 0 && tolerance < target && tolerance <= maxCounter-target
		if (err == nil) != valid {
			t.Fatalf("schedule validity %t: %v", valid, err)
		}
		if valid {
			want := observed >= 1 && observed <= maxCounter && observed-target <= tolerance && target-observed <= tolerance
			if err = p.checkSchedule(actual); (err == nil) != want {
				t.Fatalf("phase window %t: %v", want, err)
			}
		}
		ordered := slices.Clone(samples)
		slices.Sort(ordered)
		var histogram []any
		for i := 0; i < len(ordered); {
			j := i + 1
			for j < len(ordered) && ordered[i] == ordered[j] {
				j++
			}
			histogram = append(histogram, []any{observedNumber(int64(ordered[i])), observedNumber(int64(j - i))})
			i = j
		}
		count := int64(len(ordered))
		mode := change & 7
		switch mode {
		case 3:
			count++
		case 4:
			histogram[0] = []any{json.Number("0"), json.Number("0")}
		case 5:
			histogram = append(histogram, histogram[len(histogram)-1])
			count++
		case 6:
			histogram[0] = []any{json.Number("0"), json.Number("9223372036854775807")}
		default: // Retain the original population.
		}
		got, err := percentile(histogram, count)
		want := int64(ordered[(99*len(ordered)-1)/100])
		if (err == nil) != (mode < 3 || mode > 6) || err == nil && got != want {
			t.Fatalf("p99=%d expected=%d edit=%d err=%v", got, want, mode, err)
		}
	})
}
