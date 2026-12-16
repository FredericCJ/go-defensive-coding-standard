// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"strings"
	"time"
)

type component struct {
	version, digest, origin        string
	owner, risk, update, remediate string
	maintained                     bool
}

func checksum(content string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(content))) }

// B32 models an inventory frozen at the example deployment date. A later
// replay must yield the same decisions regardless of the machine clock.
func findings(subject string, installed, records map[string]component) string {
	if subject != checksum("service image") {
		return "release"
	}
	if len(installed) != len(records) {
		return "population"
	}
	for name, actual := range installed {
		row, present := records[name]
		if !present {
			return "population"
		}
		if actual.version != row.version || actual.digest != row.digest {
			return "component"
		}
		if (row.origin != "approved-build" && row.origin != "approved-runtime") || !row.maintained {
			return "origin"
		}
		if strings.TrimSpace(row.owner) == "" || strings.TrimSpace(row.risk) == "" {
			return "responsibility"
		}
		for _, date := range []string{row.update, row.remediate} {
			if _, err := time.Parse(time.DateOnly, date); err != nil || date < "2026-12-16" {
				return "deadline"
			}
		}
	}
	return ""
}

func (r *run) inventory() {
	const native = "native.codec"
	release := checksum("service image")
	actual := map[string]component{
		"go.service": {version: "1.2.0", digest: release},
		native:       {version: "2.4.0", digest: checksum("installed by operator")},
	}
	records := maps.Clone(actual)
	for name, row := range records {
		row.owner = "platform"
		row.risk = "high"
		row.maintained = true
		row.update = "2027-01-10"
		row.remediate = "2026-12-16"
		row.origin = "approved-build"
		if name == native {
			row.origin = "approved-runtime"
		}
		records[name] = row
	}
	r.verify(findings(release, actual, records) == "", "valid inventory rejected")
	r.verify(findings("different", actual, records) == "release", "release mismatch not detected")
	r.verify(findings(release, actual, map[string]component{"go.service": records["go.service"]}) == "population", "missing component not detected")
	for _, probe := range []struct {
		want   string
		change func(*component)
	}{
		{"component", func(c *component) { c.digest = release }},
		{"component", func(c *component) { c.version = "2.4.1" }},
		{"origin", func(c *component) { c.origin = "unknown" }},
		{"origin", func(c *component) { c.maintained = false }},
		{"responsibility", func(c *component) { c.owner = "" }},
		{"responsibility", func(c *component) { c.risk = "" }},
		{"deadline", func(c *component) { c.update = "2026-12-15" }},
		{"deadline", func(c *component) { c.remediate = "2026-12-15" }},
	} {
		changed := maps.Clone(records)
		row := changed[native]
		probe.change(&row)
		changed[native] = row
		got := findings(release, actual, changed)
		r.verify(got == probe.want, "expected inventory %s, got %s", probe.want, got)
	}
}
