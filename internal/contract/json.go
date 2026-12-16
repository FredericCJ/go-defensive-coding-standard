// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package contract validates exchanged data before it influences a decision.
package contract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

const maxDepth = 128

// Decode rejects ambiguous object keys at any level and preserves numeric
// literals for domain-specific range checks. Discard target on error.
func Decode(data []byte, target any) error {
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8 in JSON")
	}
	scan := json.NewDecoder(bytes.NewReader(data))
	scan.UseNumber()
	if err := value(scan, 0); err != nil {
		return fmt.Errorf("JSON at byte %d: %w", scan.InputOffset(), err)
	}
	if _, err := scan.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after JSON value")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	return dec.Decode(target)
}

func value(dec *json.Decoder, depth int) error {
	if depth > maxDepth {
		return errors.New("excessive JSON nesting")
	}
	token, err := dec.Token()
	if err != nil {
		return err
	}
	open, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	names := make(map[string]struct{})
	for dec.More() {
		if open == '{' {
			key, readErr := dec.Token()
			if readErr != nil {
				return readErr
			}
			name, valid := key.(string)
			if !valid {
				return errors.New("invalid object key")
			}
			if _, seen := names[name]; seen {
				return fmt.Errorf("duplicate JSON field %q", name)
			}
			names[name] = struct{}{}
		}
		if err = value(dec, depth+1); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}
