// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

func TestHistogram(t *testing.T) {
	for _, tc := range []struct {
		raw         string
		count, want int64
	}{
		{"[[20,99],[40,1]]", 100, 20},
		{"[[20,98],[40,2]]", 100, 40},
		{"[[20,1],[20,99]]", 100, -1},
		{"[[20,1]]", 100, -1},
		{"[[20,9223372036854775807]]", math.MaxInt64, 20},
		{"[[20,9223372036854775807],[40,1]]", math.MaxInt64, -1},
	} {
		var hist any
		if err := checkio.Decode([]byte(tc.raw), &hist); err != nil {
			t.Fatal(err)
		}
		got, err := percentile(hist, tc.count)
		if tc.want < 0 && err == nil || tc.want >= 0 && (err != nil || got != tc.want) {
			t.Errorf("%s returned %d, %v", tc.raw, got, err)
		}
	}
}

func TestLedger(t *testing.T) {
	var env, rows object
	if err := checkio.Decode([]byte(`{"pkg":{"quotaBytes":20,"peakRSSBytes":100,"peakCgroupBytes":160}}`), &env); err != nil {
		t.Fatal(err)
	}
	if err := checkio.Decode([]byte(`{"pkg":{"initialBytes":0,"finalBytes":0,"reservedBytes":40,"releasedBytes":40,"peakBytes":20,"peakRSSBytes":90,"peakCgroupBytes":130,"openBorrows":0,"uncertainReleases":0}}`), &rows); err != nil {
		t.Fatal(err)
	}
	ids, err := Ledger(env, rows)
	if err != nil || len(ids) > 0 {
		t.Fatalf("unexpected results %v %v", ids, err)
	}
	row, ok := rows["pkg"].(object)
	if !ok {
		t.Fatal("malformed fixture")
	}
	row["peakBytes"] = json.Number("21")
	row["openBorrows"] = json.Number("1")
	ids, err = Ledger(env, rows)
	if err != nil || !slices.Equal(ids, []string{"MEM-12", "MEM-13"}) {
		t.Fatalf("lost independent violations %v %v", ids, err)
	}
}

func TestEvidenceContainment(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(path, []byte("unrelated"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"link", path, "../outside"} {
		if _, err := contained(root, name); err == nil {
			t.Errorf("escaped via %q", name)
		}
	}
}

func FuzzLatency(f *testing.F) {
	f.Add(`[[1,99],[30,1]]`, int64(100))
	f.Add(`[[1,-1]]`, int64(1))
	f.Add(`[[1,99],[1,1]]`, int64(100))
	f.Fuzz(func(t *testing.T, raw string, count int64) {
		if len(raw) > 4096 || count < 1 {
			return
		}
		var data any
		if err := checkio.Decode([]byte(raw), &data); err != nil {
			return
		}
		threshold, err := percentile(data, count)
		if err == nil && threshold < 0 {
			t.Error("accepted a negative percentile")
		}
	})
}
