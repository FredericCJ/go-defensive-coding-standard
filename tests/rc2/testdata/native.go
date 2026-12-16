// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package contracts contains only experimental witnesses for the GDCS batteries.
package contracts

/*
#include <stdlib.h>
#include <string.h>

// Return n when the terminator is missing, without a search beyond the buffer.
static size_t terminated_size(const void *p, size_t n) {
    const char *start = p;
    const char *end = memchr(start, 0, n);
    return end == NULL ? n : (size_t)(end - start);
}
*/
import "C"

import (
	"errors"
	"math"
	"strings"
)

var errBounds = errors.New("foreign length outside contract")

// This adapter accepts an exact byte count, or a buffer containing exactly
// one trailing zero. C.GoStringN is bounded by a C int on linux/amd64.
func readNative(data []byte, n int, terminated bool) (string, error) {
	if n != len(data) || n > math.MaxInt32 {
		return "", errBounds
	}
	if n == 0 {
		if terminated {
			return "", errBounds
		}
		return "", nil
	}
	p := C.CBytes(data)
	defer C.free(p)
	if terminated {
		if C.terminated_size(p, C.size_t(n)) != C.size_t(n-1) {
			return "", errBounds
		}
		n--
	}
	return C.GoStringN((*C.char)(p), C.int(n)), nil
}

func terminatedRoundTrip(s string) (string, error) {
	if len(s) >= math.MaxInt32 || strings.IndexByte(s, 0) >= 0 {
		return "", errBounds
	}
	buf := append([]byte(s), 0)
	return readNative(buf, len(buf), true)
}
