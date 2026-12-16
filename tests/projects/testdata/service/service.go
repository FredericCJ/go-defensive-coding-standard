// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package service exposes a validation endpoint without external dependencies.
package service

import (
	"io"
	"net/http"

	"example.org/study/count"
)

// Validate checks a POST body containing exactly one decimal count. The server
// owns the request body and must enforce read deadlines. No input is echoed.
func Validate(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(req.Body, count.MaxBytes+1))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(raw) > count.MaxBytes {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	if _, err = count.Parse(string(raw)); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
