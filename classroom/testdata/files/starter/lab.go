// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package files reads a bounded JSON print order.
package files

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

const maxBytes = 128

// pages consumes one complete print order from a finite local stream.
func pages(r io.Reader) (int, error) {
	var raw [maxBytes]byte
	n, err := r.Read(raw[:])
	if err != nil {
		return 0, err
	}
	var order struct {
		Pages int `json:"pages"`
	}
	if err = json.NewDecoder(bytes.NewReader(raw[:n])).Decode(&order); err != nil {
		return 0, err
	}
	if order.Pages < 1 || order.Pages > 999 {
		return 0, errors.New("page count out of range")
	}
	return order.Pages, nil
}
