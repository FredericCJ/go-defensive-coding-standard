// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package tables

import (
	"strings"
	"testing"
)

func TestReplaceOneTable(t *testing.T) {
	result := table{heading: "Run | Upper"}
	result.add("one", "0.524")
	const input = "intro\n| Run | Upper |\n|---|---:|\n| old | row |\n\nend\n"
	const want = "intro\n| Run | Upper |\n|---|---:|\n| one | 0.524 |\n\nend\n"
	for _, source := range []string{input, want} {
		got, err := result.fill(source)
		if err != nil || got != want {
			t.Fatalf("lost table context: %q, %v", got, err)
		}
	}
	for _, source := range []string{"", input + input, strings.Replace(input, "|---:|", "|", 1), strings.Replace(input, "\n\nend", "\nend", 1)} {
		if _, err := result.fill(source); err == nil {
			t.Errorf("accepted %q", source)
		}
	}
}

func TestBenchmarks(t *testing.T) {
	const line = "BenchmarkWork/B17-2 1234 290.7 ns/op 8192 B/op 1 allocs/op"
	got, err := benchmark("goos: linux\n"+line+"\nPASS", "B17")
	if err != nil || got != [3]float64{290.7, 8192, 1} {
		t.Fatalf("%v: %v", got, err)
	}
	for _, log := range []string{"", line + "\n" + line, strings.Replace(line, "290.7", "NaN", 1), strings.Replace(line, "B/op", "KiB/op", 1), strings.Replace(line, "B17", "B19", 1)} {
		if _, err = benchmark(log, "B17"); err == nil {
			t.Errorf("accepted %q", log)
		}
	}
}

func TestInclusiveBound(t *testing.T) {
	p := window{DurationNs: 1e6, Operations: 4096, LatencyNs: [][2]int64{{64, 4056}, {128, 40}}}
	v, err := p.bound()
	if err != nil || v != 64 {
		t.Fatalf("exact rank: %v %v", v, err)
	}
	p.LatencyNs = [][2]int64{{64, 4055}, {128, 41}}
	v, err = p.bound()
	if err != nil || v != 128 {
		t.Fatalf("past rank: %v %v", v, err)
	}
	p.LatencyNs = [][2]int64{{64, 4056}, {128, 39}}
	if _, err = p.bound(); err == nil {
		t.Fatal("accepted short histogram")
	}
}

func TestMedian(t *testing.T) {
	in := series{8, 1, 3, 2}
	if in.median() != 2.5 || in[0] != 8 || grouped(1138515, 0) != "1,138,515" {
		t.Fatal("unexpected aggregation")
	}
	if got := pair(in, series{7, 4}, -1); got != "2.5 / 5.5" {
		t.Fatalf("lost fractional result %s", got)
	}
}
