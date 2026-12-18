// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package lineage audits the three public provision indexes and tracks the
// obligations retained from the second edition of GDCS.
package lineage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"unicode/utf16"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

const (
	snapshotPath = "evidence/lineage/v2.0.1.json"
	snapshotHash = "a4d89e7cf33ddfee7740464a2062a1f69679c0529369abcc229d8b1da6a0e74e"
	registerHash = "fdfb2bfbd8520a75ef322f2a6d462d27bb55d9c082c5eb153ecf3ed70c6434af"
)

var comparison = []string{"id", "level", "verification", "requirement", "applicability", "checks", "deviations"}

type original struct {
	Level  string `json:"level"`
	Digest string `json:"digest"`
}

type object = map[string]any

// Preserve the exact, sorted-key receipt format used before the migration.
// JSON separators include one space outside strings. The frozen policy uses
// ASCII escapes, whereas the later review digest binds actual UTF-8 bytes.
func canonical(value any, ascii bool) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	src := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	out := make([]byte, 0, len(src))
	quoted, escaped := false, false
	for _, ch := range string(src) {
		if escaped {
			out = append(out, string(ch)...)
			escaped = false
			continue
		}
		switch ch {
		case '\\':
			escaped = true
		case '"':
			quoted = !quoted
		case ':', ',':
			if !quoted {
				out = append(out, string(ch)...)
				out = append(out, ' ')
				continue
			}
		}
		if ascii && ch > 126 {
			if ch > 0xffff {
				high, low := utf16.EncodeRune(ch)
				out = fmt.Appendf(out, "\\u%04x\\u%04x", high, low)
			} else {
				out = fmt.Appendf(out, "\\u%04x", ch)
			}
			continue
		}
		out = append(out, string(ch)...)
	}
	return out, nil
}

func policy(row object) (original, error) {
	fields := make(object, len(comparison))
	for _, key := range comparison {
		v, ok := row[key]
		if !ok {
			return original{}, fmt.Errorf("missing policy field %q", key)
		}
		fields[key] = v
	}
	level, ok := row["level"].(string)
	if !ok || level == "" {
		return original{}, errors.New("missing directive level")
	}
	raw, err := canonical(fields, true)
	if err != nil {
		return original{}, err
	}
	return original{Level: level, Digest: checkio.Sum(raw)}, nil
}

func baseline() (map[string]original, error) {
	raw, err := checkio.Read(snapshotPath)
	if err != nil {
		return nil, err
	}
	if checkio.Sum(raw) != snapshotHash {
		return nil, errors.New("unexpected v2.0.1 baseline snapshot")
	}
	var base map[string]original
	if err = checkio.Decode(raw, &base); err != nil {
		return nil, err
	}
	return base, nil
}

// CheckBaseline reconstructs every policy hash from an unmodified copy of
// the tagged v2.0.1 register.
func CheckBaseline(path string) error {
	raw, err := checkio.Read(path)
	if err != nil {
		return err
	}
	if checkio.Sum(raw) != registerHash {
		return errors.New("expected the tagged v2.0.1 register")
	}
	_, items, err := decodeRegister(raw)
	if err != nil {
		return err
	}
	frozen, err := baseline()
	if err != nil {
		return err
	}
	rebuilt := make(map[string]original, len(items))
	for _, row := range items {
		entry, policyErr := policy(row)
		if policyErr != nil {
			return policyErr
		}
		rebuilt[key(row, "id")] = entry
	}
	if !maps.Equal(frozen, rebuilt) {
		return errors.New("reconstructed baseline differs from migration snapshot")
	}
	return nil
}

// ReviewedDigest computes a candidate digest only. It cannot renew or
// validate a source review. Generate requires the matching review receipt.
func ReviewedDigest() (string, error) {
	s, err := load()
	if err != nil {
		return "", err
	}
	return s.reviewedDigest()
}

func (s study) reviewedDigest() (string, error) {
	var rows []object
	codes := make(map[string]bool)
	for _, p := range s.Index.Provisions {
		if p.Source != misra {
			continue
		}
		rows = append(rows, object{"id": p.ID, "source": p.Source, "disposition": p.Disposition,
			"directives": p.Directives, "rationale": p.Rationale})
		for _, id := range p.Directives {
			codes[id] = true
		}
	}
	terms := make(map[string]object, len(codes))
	for _, row := range s.Rules {
		id := key(row, "id")
		if codes[id] {
			term := maps.Clone(row)
			delete(term, "revision")
			terms[id] = term
		}
	}
	data, err := canonical([]any{rows, terms}, false)
	if err != nil {
		return "", err
	}
	return checkio.Sum(data), nil
}

func (s study) receipt() (json.RawMessage, error) {
	raw, err := checkio.Read("evidence/lineage/review.json")
	if err != nil {
		return nil, err
	}
	var doc object
	if err = checkio.Decode(raw, &doc); err != nil {
		return nil, err
	}
	digest, err := s.reviewedDigest()
	if err != nil {
		return nil, err
	}
	invalid := key(doc, "reviewed_sha256") != digest || doc["inventory"] != json.Number("223") ||
		doc["active"] != json.Number("222") || doc["independent"] != false
	inactive, ok := doc["inactive"].([]any)
	if invalid || !ok || !slices.Equal(inactive, []any{"R15.5"}) {
		return nil, errors.New("missing or stale MISRA comparison record")
	}
	for _, field := range []string{"method", "date", "reviewer", "limits"} {
		if key(doc, field) == "" {
			return nil, fmt.Errorf("missing review field %s", field)
		}
	}
	return raw, nil
}
