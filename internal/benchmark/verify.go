// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package benchmark

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

const evidencePath = "evidence/migration/comparison.json"

// Historical validates the frozen v4 migration experiment. New releases
// validate their actual binaries separately by rebuilding the current source.
func Historical() error {
	data, err := host.Read(evidencePath)
	if err != nil {
		return err
	}
	if host.Sum(data) != "916bf50f18d589675a2bdafa7da9ba7a352eec1b0a0b18703cb6b7df62714cee" {
		return errors.New("archived v4 comparison changed")
	}
	rec, err := readRecord(data)
	if err != nil {
		return err
	}
	return validateRecord(rec)
}

// Verify checks the stored experiment against the staged release without
// Docker, network access, a local Git history or a legacy interpreter.
func Verify() error {
	data, err := host.Read(evidencePath)
	if err != nil {
		return err
	}
	rec, err := readRecord(data)
	if err != nil {
		return fmt.Errorf("%s: %w", evidencePath, err)
	}
	if err = validateRecord(rec); err != nil {
		return fmt.Errorf("%s: %w", evidencePath, err)
	}
	// Both compiler rows must describe the same two release executables.
	return verify(current, rec.Results[0].Images[current].Tools)
}

func readRecord(data []byte) (record, error) {
	var rec record
	if len(data) > 1<<20 {
		return rec, errors.New("oversized migration record")
	}
	if err := contract.Decode(data, &rec); err != nil {
		return record{}, err
	}
	// Reconstruct the recorder's wire format. This also rejects null or
	// absent round zero and alternate spellings of struct field names.
	wire, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return record{}, err
	}
	if !bytes.Equal(data, append(wire, '\n')) {
		return record{}, errors.New("unexpected migration record encoding")
	}
	return rec, nil
}

func validDigest(s string) bool {
	return len(s) == 64 && strings.Trim(s, "0123456789abcdef") == "" && strings.Trim(s, "0") != ""
}

// The signed baseline fixes both the count fixture and its expected
// normalized outputs. Recalibrate these fingerprints with the fixture.
type expectedRun struct {
	version        string
	compiler       artifact
	native, layout string
}

func validateRecord(rec record) error {
	if rec.Copyright != "2026 FredericCJ" || rec.License != "MPL-2.0" || rec.Tag != tag || rec.Commit != commit ||
		rec.Source != (artifact{71680, "7a9c4bafe32f6e165bfd33fc738dd6c09254002deedeeacc67d72d751dc1d5c3"}) {
		return errors.New("expected the verified v3.1.0 study archive")
	}
	if rec.Started.Location() != time.UTC || rec.Started.Unix() < 1797426489 || !validDigest(rec.Database) {
		return errors.New("invalid measurement date or database digest")
	}
	expected := []expectedRun{
		{"1.26.12", artifact{15675106, "1ab3b2ed59d179838467f14adbbbb9d0a852b203653aead268356465c3d4039f"},
			"148291b2dd7d90dcd1aefc809690540cf0bd67e9392c582c72e2321bde905913",
			"68485ddfc1f6b5157d1ccb81e81d55eb05f3f5b49689ab51e5faf8cd5915b977"},
		{"1.27.5", artifact{17304290, "309fc42328fbde1e2e57f9f464c0114f7c2a87cd9096c054ea7fb258894168c9"},
			"379a53d282a0f29fe93b8ac511f2632e3f19cba352513e19d1970f9398393e6f",
			"c4fef3eb5740e95fd0f54d0fb26d8954aa4d4b0b0165287aacb69df3607a202d"},
	}
	if len(rec.Results) != len(expected) {
		return errors.New("expected both compiler comparisons")
	}
	seen := map[string]bool{}
	kit := rec.Results[0].Images[current].Tools
	for i, want := range expected {
		result := rec.Results[i]
		if err := verifyImages(result, want, kit, seen); err != nil {
			return fmt.Errorf("compiler %s: %w", want.version, err)
		}
		if err := verifyRounds(result, want); err != nil {
			return fmt.Errorf("compiler %s: %w", want.version, err)
		}
	}
	return nil
}

func verifyImages(result comparison, want expectedRun, kit installation, seen map[string]bool) error {
	if result.Compiler != want.version || len(result.Images) != 2 {
		return errors.New("unexpected compiler or image inventory")
	}
	common := map[string]artifact{
		"go":            want.compiler,
		"gofmt1.26":     {3110743, "8623d5c91696df8aa3d3ca55916ae7605e80ca41659c6d1a69aeaaabf53c8457"},
		"goimports1.26": {8177390, "ef632ddbdf20f7c0f791344687504eaa8a000c30b697e358d27a3678c6f32b1e"},
		"golangci-lint": {41914528, "604edcaed6c6bcd19557b8d438852be9193526e82aec13bcc27307db7f101aaa"},
		"govulncheck":   {16009177, "c472d041096ff5fbd7a95a7e00257d7bad730c8ac72429ce1bc616e092829d28"},
	}
	for _, edition := range []string{reference, current} {
		img := result.Images[edition]
		id, ok := strings.CutPrefix(img.ID, "sha256:")
		if !ok || !validDigest(id) || seen[id] {
			return fmt.Errorf("missing or repeated %s image identity", edition)
		}
		seen[id] = true
		tools := img.Tools
		if tools.Compiler != "go"+want.version || !maps.Equal(tools.Toolchain, common) {
			return fmt.Errorf("unexpected %s compiler or toolchain", edition)
		}
		if edition == reference {
			if err := verify(reference, tools); err != nil {
				return err
			}
			if tools.Driver.Bytes != 19007 || tools.Analyzer.Bytes != 10284948 || tools.Interpreter.Bytes != 6832784 {
				return errors.New("unexpected v3.1.0 tool sizes")
			}
		} else if tools.Interpreter != nil || tools.Driver != kit.Driver || tools.Analyzer != kit.Analyzer ||
			!validDigest(tools.Driver.SHA) || !validDigest(tools.Analyzer.SHA) || tools.Driver.SHA == tools.Analyzer.SHA {
			return errors.New("inconsistent kit executables")
		}
		remaining := img.Bytes
		if remaining <= 0 {
			return errors.New("invalid image size")
		}
		for _, item := range []artifact{tools.Driver, tools.Analyzer, common["go"], common["goimports1.26"], common["gofmt1.26"], common["golangci-lint"], common["govulncheck"]} {
			if item.Bytes <= 0 || item.Bytes >= remaining {
				return fmt.Errorf("invalid %s image or tool size", edition)
			}
			remaining -= item.Bytes
		}
	}
	return nil
}

func verifyRounds(result comparison, want expectedRun) error {
	const pairs = rounds + 1
	if len(result.Observations) != 4*pairs || len(result.Allocations) != 2*rounds {
		return errors.New("missing or extra timed runs or Go allocation calls")
	}
	for i, mode := range []string{"native", "layout"} {
		digest := []string{want.native, want.layout}[i]
		for round := range pairs {
			pair := i*pairs + round
			for side := range 2 {
				obs := result.Observations[2*pair+side]
				edition := current
				if (pair+side)%2 != 0 {
					edition = reference
				}
				if obs.Mode != mode || obs.Round != round || obs.Edition != edition || obs.Digest != digest {
					return fmt.Errorf("unexpected %s round %d edition, order or normalized report", mode, round)
				}
				if obs.Elapsed <= 0 || obs.CPU <= 0 || obs.PeakRSS <= 0 || obs.PeakRSS%1024 != 0 || obs.PeakRSS > 4<<30 {
					return fmt.Errorf("invalid %s round %d measurement", mode, round)
				}
			}
		}
		for _, a := range result.Allocations[i*rounds : (i+1)*rounds] {
			if a.Mode != mode || a.Objects == 0 || a.Bytes < a.Objects {
				return fmt.Errorf("invalid %s allocations", mode)
			}
		}
	}
	return nil
}
