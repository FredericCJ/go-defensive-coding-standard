// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type brokenReader struct{}

func (brokenReader) Read(p []byte) (int, error) {
	return copy(p, "1"), io.ErrUnexpectedEOF
}

func TestValidation(t *testing.T) {
	large := strings.NewReader(strings.Repeat("1", 4096))
	for _, tc := range []struct {
		method string
		body   io.Reader
		status int
	}{
		{http.MethodPost, strings.NewReader("65535"), 204},
		{http.MethodPost, strings.NewReader("65536"), 400},
		{http.MethodPost, strings.NewReader("655350"), 413},
		{http.MethodPost, large, 413},
		{http.MethodPost, brokenReader{}, 400},
		{http.MethodGet, nil, 405},
	} {
		req := httptest.NewRequestWithContext(t.Context(), tc.method, "/", tc.body)
		req.ContentLength = -1
		resp := httptest.NewRecorder()
		Validate(resp, req)
		if resp.Code != tc.status || resp.Body.Len() != 0 {
			t.Errorf("got status %d and %d bytes, want %d and no body", resp.Code, resp.Body.Len(), tc.status)
		}
	}
	if large.Len() != 4096-6 {
		t.Error("unexpected body read budget")
	}
}
