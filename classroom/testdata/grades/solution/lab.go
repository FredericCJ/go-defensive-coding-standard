// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package grades imports classroom scores.
package grades

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"maps"
	"strconv"
)

const maxFrame = 4096

// apply imports a complete CSV batch into a non-nil, exclusively owned map.
func apply(book map[string]int, frame []byte) error {
	if len(frame) > maxFrame {
		return errors.New("batch too large")
	}
	pending := make(map[string]int)
	reader := csv.NewReader(bytes.NewReader(frame))
	reader.FieldsPerRecord = 2
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name := fields[0]
		_, existing := book[name]
		_, repeated := pending[name]
		if name == "" || existing || repeated {
			return errors.New("missing or duplicate name")
		}
		score, err := strconv.Atoi(fields[1])
		if err != nil {
			return err
		}
		if score < 0 || score > 100 {
			return errors.New("score out of range")
		}
		pending[name] = score
	}
	maps.Copy(book, pending)
	return nil
}
