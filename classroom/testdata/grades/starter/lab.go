// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package grades imports classroom scores.
package grades

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
)

const maxFrame = 4096

// apply imports a complete CSV batch into a non-nil, exclusively owned map.
func apply(book map[string]int, frame []byte) error {
	reader := csv.NewReader(io.LimitReader(bytes.NewReader(frame), maxFrame))
	reader.FieldsPerRecord = 2
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := fields[0]
		if name == "" || book[name] != 0 {
			return errors.New("missing or duplicate name")
		}
		score, err := strconv.Atoi(fields[1])
		if err != nil {
			return err
		}
		book[name] = score
	}
}
