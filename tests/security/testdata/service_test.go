// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package security exercises synthetic service and release decisions offline.
package security

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Identity is supplied by a simulated trusted session store. The request
// cannot choose the caller, tenant or role. Times are logical clock ticks.
type session struct {
	tenant, subject, audience, role string
	expires                         int
	revoked                         bool
}

func writer() session {
	return session{tenant: "alpha", subject: "lee", audience: "orders", role: "writer", expires: 101}
}

type order struct {
	tenant, owner, private string
	units                  int
}

type service struct {
	mu     sync.Mutex
	record order
	events []string
}

func store() *service {
	return &service{record: order{tenant: "alpha", owner: "lee", private: "internal-only"}}
}

// Only one field is writable. Require the exact key, one integer and EOF.
func decodeUnits(r io.Reader) (int, error) {
	d := json.NewDecoder(r)
	next := func(expected any) error {
		v, err := d.Token()
		if err != nil {
			return err
		}
		if v != expected {
			return errors.New("unexpected token")
		}
		return nil
	}
	for _, expected := range []any{json.Delim('{'), "units"} {
		if err := next(expected); err != nil {
			return 0, err
		}
	}
	var units int
	if err := d.Decode(&units); err != nil {
		return 0, err
	}
	if err := next(json.Delim('}')); err != nil {
		return 0, err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return 0, errors.New("unexpected data")
		}
		return 0, err
	}
	return units, nil
}

// This deliberately serializes requests for a single in-memory order.
// The fixture omits a production server, parser chain and persistent store.
func (s *service) serve(w http.ResponseWriter, r *http.Request, user session, policyReady bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	deny := func(status int) {
		s.events = append(s.events, http.StatusText(status))
		http.Error(w, "request rejected", status)
	}
	if !policyReady {
		deny(http.StatusServiceUnavailable)
		return
	}
	if user.subject == "" || user.revoked || user.expires <= 100 || user.audience != "orders" {
		deny(http.StatusUnauthorized)
		return
	}
	if user.tenant != s.record.tenant || user.subject != s.record.owner || r.URL.Path != "/orders/1" ||
		(user.role != "writer" && user.role != "reader") {
		deny(http.StatusForbidden)
		return
	}
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]int{"units": s.record.units}); err != nil {
			s.events = append(s.events, "write failed")
		}
	case http.MethodPost:
		if user.role != "writer" {
			deny(http.StatusForbidden)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			deny(http.StatusUnsupportedMediaType)
			return
		}
		units, err := decodeUnits(http.MaxBytesReader(w, r.Body, 32))
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			deny(http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil || units < 1 || units > 2 {
			deny(http.StatusBadRequest)
			return
		}
		if s.record.units != 0 {
			deny(http.StatusConflict)
			return
		}
		s.record.units = units
		w.WriteHeader(http.StatusNoContent)
	default:
		deny(http.StatusMethodNotAllowed)
	}
}

func submit(s *service, user session, method, path, media, body string, ready bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", media)
	w := httptest.NewRecorder()
	s.serve(w, r, user, ready)
	return w
}

const (
	path  = "/orders/1"
	media = "application/json"
	valid = `{"units":1}`
)

func checkDenial(t *testing.T, s *service, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want || w.Body.String() != "request rejected\n" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected denial %d %q", w.Code, w.Body.String())
	}
	if s.record != store().record || len(s.events) != 1 || s.events[0] != http.StatusText(want) {
		t.Fatalf("unexpected state or event after denial %#v %q", s.record, s.events)
	}
}

func TestB14Prevention(t *testing.T) {
	for _, tc := range []struct {
		name, body, media string
		ready             bool
		want              int
	}{
		{"wrong-type", valid, "text/plain", true, 415},
		{"truncated", `{"units":`, media, true, 400},
		{"duplicate", `{"units":1,"units":2}`, media, true, 400},
		{"trailing", valid + valid, media, true, 400},
		{"over-budget", valid + strings.Repeat(" ", 33-len(valid)), media, true, 413},
		{"zero", `{"units":0}`, media, true, 400},
		{"excess", `{"units":3}`, media, true, 400},
		{"policy-offline", valid, media, false, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store()
			w := submit(s, writer(), "POST", path, tc.media, tc.body, tc.ready)
			checkDenial(t, s, w, tc.want)
			w = submit(s, writer(), "POST", path, media, valid+strings.Repeat(" ", 32-len(valid)), true)
			if w.Code != 204 || s.record.units != 1 {
				t.Fatalf("valid 32-byte request after rejection returned %d", w.Code)
			}
		})
	}
}

func TestB14OneTransition(t *testing.T) {
	s := store()
	codes := make(chan int, 2)
	for range 2 {
		go func() {
			codes <- submit(s, writer(), "POST", path, media, valid, true).Code
		}()
	}
	a, b := <-codes, <-codes
	if !((a == 204 && b == 409) || (a == 409 && b == 204)) || s.record.units != 1 {
		t.Fatalf("expected exactly one commit, got %d and %d", a, b)
	}
}

func TestB15Authorization(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*session)
		want   int
	}{
		{"tenant", func(u *session) { u.tenant = "beta" }, 403},
		{"owner", func(u *session) { u.subject = "kim" }, 403},
		{"anonymous", func(u *session) { u.subject = "" }, 401},
		{"expired", func(u *session) { u.expires = 100 }, 401},
		{"revoked", func(u *session) { u.revoked = true }, 401},
		{"recipient", func(u *session) { u.audience = "other" }, 401},
		{"unknown-role", func(u *session) { u.role = "" }, 403},
	} {
		for _, method := range []string{"GET", "POST"} {
			t.Run(tc.name+"-"+method, func(t *testing.T) {
				u, s := writer(), store()
				tc.mutate(&u)
				checkDenial(t, s, submit(s, u, method, path, media, valid, true), tc.want)
			})
		}
	}
	t.Run("reader", func(t *testing.T) {
		u, s := writer(), store()
		u.role = "reader"
		w := submit(s, u, "GET", path, "", "", true)
		if w.Code != 200 || w.Body.String() != "{\"units\":0}\n" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected public fields %d %q", w.Code, w.Body.String())
		}
		checkDenial(t, s, submit(s, u, "POST", path, media, valid, true), 403)
	})
	t.Run("forbidden-field", func(t *testing.T) {
		s := store()
		checkDenial(t, s, submit(s, writer(), "POST", path, media, `{"units":1,"owner":"kim"}`, true), 400)
	})
	t.Run("different-object", func(t *testing.T) {
		s := store()
		checkDenial(t, s, submit(s, writer(), "GET", "/orders/2", "", "", true), 403)
	})
}
