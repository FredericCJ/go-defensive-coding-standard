// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package tables derives publication tables from verified memory evidence.
package tables

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/memory"
)

const mib = 1 << 20

type table struct {
	heading string
	rows    []string
}

func (t *table) add(cells ...string) {
	t.rows = append(t.rows, "| "+strings.Join(cells, " | ")+" |")
}

// Preserve authors' prose and alignment. Only replace the rows of a uniquely
// identifiable Markdown table, failing if the table moved into a new format.
func (t table) fill(source string) (string, error) {
	marker := "\n| " + t.heading + " |\n"
	if strings.Count(source, marker) != 1 || len(t.rows) == 0 {
		return "", fmt.Errorf("expected one populated table %q", t.heading)
	}
	before, after, _ := strings.Cut(source, marker)
	alignment, body, ok := strings.Cut(after, "\n")
	if !ok || !strings.HasPrefix(alignment, "|---") || strings.Count(alignment, "|") != strings.Count(marker, "|") {
		return "", fmt.Errorf("invalid table separator %q", alignment)
	}
	for strings.HasPrefix(body, "|") {
		_, body, ok = strings.Cut(body, "\n")
		if !ok {
			return "", errors.New("unterminated result table")
		}
	}
	if body != "" && !strings.HasPrefix(body, "\n") {
		return "", errors.New("missing blank line below results")
	}
	return before + marker + alignment + "\n" + strings.Join(t.rows, "\n") + "\n" + body, nil
}

type series []float64

// medians are computed from ten verified runs, before rounding for display.
func (s series) median() float64 {
	v := slices.Sorted(slices.Values(s))
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

func neat(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

func grouped(value float64, decimals int) string {
	n := strconv.FormatFloat(value, 'f', decimals, 64)
	whole, _, _ := strings.Cut(n, ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		n = n[:i] + "," + n[i:]
	}
	return n
}

// Run verifies the exact protocol inputs and checked results before using any
// measurements. Check mode is read-only. Write mode also exports the original
// benchmark streams for optional independent statistical analysis.
func Run(check bool) error {
	if err := memory.Verify(); err != nil {
		return err
	}
	paired := []table{
		{heading: "Go and case | p50 µs | p99 µs | kops/s | B/op | Alloc/op"},
		{heading: "Go and case | Auto GC | GC ms | Assist ms | Live | Scan"},
		{heading: "Go and case | Cold | Burst | Recovered | RSS | Cgroup"},
		{heading: "Go and case | Side | Median ns/op | Range ns/op | B/op | Alloc/op"},
		{heading: "Go | B18 checkpoint µs | Worst p99 ms | Peak cgroup MiB"},
	}
	service := []table{
		{heading: "Go | Highest p99 bound (ms) | Lowest requests/s | Highest RSS (MiB) | Highest cgroup charge (MiB)"},
		{heading: "Go | Phase | Allocated B/request | p99 bound (µs) | Requests/s | GC cycles | GC CPU (ms)"},
		{heading: "Go | GC in drain | Same live reading | RSS peak fell | Cgroup peak fell"},
	}
	outputs := map[string][]byte{}
	for _, version := range []string{"1.26.12", "1.27.5"} {
		if err := compare(version, paired, outputs); err != nil {
			return fmt.Errorf("paired %s: %w", version, err)
		}
		if err := continuous(version, service); err != nil {
			return fmt.Errorf("continuous %s: %w", version, err)
		}
	}
	for name, sections := range map[string][]table{"docs/memory.md": paired, "docs/continuous.md": service} {
		original, err := host.Read(name)
		if err != nil {
			return err
		}
		text := string(original)
		for _, section := range sections {
			text, err = section.fill(text)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if !bytes.Equal(original, []byte(text)) {
			if check {
				return fmt.Errorf("stale tables in %s, regenerate with gdcsdev tables", name)
			}
			outputs[name] = []byte(text)
		}
	}
	if !check {
		for path, data := range outputs {
			if err := host.Write(path, data); err != nil {
				return err
			}
		}
	}
	return nil
}

// Project a subset of the fields after memory.Verify's strict full decode.
func project(file string, into any) error {
	data, err := host.Read(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}
