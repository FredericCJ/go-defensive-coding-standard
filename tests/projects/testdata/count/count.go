// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package count parses the canonical unsigned 16-bit decimal wire format.
package count

import (
	"errors"
	"strconv"
)

// MaxBytes is the maximum number of bytes in a valid count.
const MaxBytes = 5

// ErrInvalid identifies a count outside 0..65535 or in a noncanonical form.
var ErrInvalid = errors.New("invalid count")

// Parse accepts ASCII digits with no leading zeros except for zero itself.
// All invalid inputs yield zero and ErrInvalid.
func Parse(s string) (uint16, error) {
	if len(s) > MaxBytes || (len(s) > 1 && s[0] == '0') {
		return 0, ErrInvalid
	}
	value, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, ErrInvalid
	}
	return uint16(value), nil
}
