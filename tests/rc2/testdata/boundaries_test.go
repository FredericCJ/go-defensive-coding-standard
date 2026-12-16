// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contracts

import (
	"crypto/sha256"
	"errors"
	"maps"
	"slices"
	"testing"
)

// A synthetic board's linked slot labels. The simulator has no real boot
// image, handlers, trap stack or interrupts. It checks inventory consistency.
type bootModel struct {
	slots          []string
	ready, enabled bool
	handled        int
}

func (b *bootModel) start() string {
	if b.enabled && !b.ready {
		return "early enable"
	}
	if len(b.slots) != 3 {
		return "inventory"
	}
	if b.slots[1] != "reserved" {
		return "reserved slot"
	}
	if b.slots[0] != "reset" || b.slots[2] != "timer" {
		return "routing"
	}
	b.ready = true
	b.enabled = true
	return ""
}

func (b *bootModel) deliver(slot int) {
	if !b.ready || !b.enabled || slot != 2 {
		b.enabled = false
		return
	}
	b.handled++
}

func TestB30StartupModel(t *testing.T) {
	b := bootModel{slots: []string{"reset", "reserved", "timer"}}
	for _, tc := range []struct {
		model bootModel
		want  string
	}{
		{bootModel{slots: b.slots[:2]}, "inventory"},
		{bootModel{slots: []string{"reset", "timer", "timer"}}, "reserved slot"},
		{bootModel{slots: []string{"reset", "reserved", "reset"}}, "routing"},
		{bootModel{slots: b.slots, enabled: true}, "early enable"},
	} {
		if got := tc.model.start(); got != tc.want {
			t.Fatal("SYS-08 malformed inventory", got, tc.want)
		}
	}
	if b.start() != "" {
		t.Fatal("SYS-08 startup")
	}
	b.deliver(8)
	b.deliver(2)
	if b.handled != 0 || b.enabled {
		t.Fatal("SYS-08 unexpected delivery")
	}
	if b.start() != "" {
		t.Fatal("SYS-08 recovery")
	}
	b.deliver(2)
	if b.handled != 1 {
		t.Fatal("SYS-08 no recovery")
	}
}

// The following role-specific models consume results from test doubles.
// They make no claims about a scanner, identity provider or media protocol.
type verdict struct {
	accepted bool
	digest   [sha256.Size]byte
	policy   string
	expires  int
}

func publishFile(data []byte, scan *verdict, now int) ([]byte, bool) {
	snapshot := slices.Clone(data)
	if scan == nil || !scan.accepted || scan.digest != sha256.Sum256(snapshot) || scan.policy != "p1" || scan.expires <= now {
		return nil, false
	}
	return snapshot, true
}

func TestB31Quarantine(t *testing.T) {
	data := []byte("a")
	scan := verdict{true, sha256.Sum256(data), "p1", 50}
	snapshot, ok := publishFile(data, &scan, 49)
	data[0] = 'b'
	if !ok || string(snapshot) != "a" {
		t.Fatal("SEC-13 immutable release")
	}
	denied := scan
	denied.accepted = false
	stale := scan
	stale.policy = "old"
	for _, tc := range []struct {
		object string
		scan   *verdict
		now    int
	}{
		{"b", &scan, 49}, {"a", &scan, 50}, {"a", nil, 49}, {"a", &denied, 49}, {"a", &stale, 49},
	} {
		if got, ok := publishFile([]byte(tc.object), tc.scan, tc.now); ok || got != nil {
			t.Fatal("SEC-13 unexpected release", tc.object, tc.now)
		}
	}
}

type grant struct {
	client, resource, scope string
	until                   int
}

type issuer struct {
	session string
	consent *grant
}

func (s *issuer) issue(g grant, now int, flow string) bool {
	return flow == "code" && s.session != "" && s.consent != nil && *s.consent == g && now < g.until
}

func (s *issuer) logout(bound string, confirmed bool) {
	if bound == s.session || confirmed {
		s.session = ""
	}
}

func TestB31Grant(t *testing.T) {
	read := grant{"viewer", "A", "read", 50}
	auth := issuer{session: "s1"}
	if auth.issue(read, 49, "code") {
		t.Fatal("SEC-14 consent absent")
	}
	auth.consent = &read
	auth.logout("s2", false)
	if auth.session != "s1" || !auth.issue(read, 49, "code") {
		t.Fatal("SEC-14 unrelated logout")
	}
	for _, request := range []grant{
		{"other", "A", "read", 50}, {"viewer", "B", "read", 50},
		{"viewer", "A", "write", 50}, {"viewer", "A", "read", 51},
	} {
		if auth.issue(request, 49, "code") {
			t.Fatal("SEC-14 expanded grant")
		}
	}
	if auth.issue(read, 50, "code") || auth.issue(read, 49, "token") {
		t.Fatal("SEC-14 expiry or flow")
	}
	auth.consent = nil
	if auth.issue(read, 49, "code") {
		t.Fatal("SEC-14 revoked grant")
	}
	auth.logout("s2", true)
	if auth.session != "" {
		t.Fatal("SEC-14 confirmed logout")
	}
}

// Only copy approved values after validating the entire input. This tests
// the Go boundary before a browser host would receive the result.
func applyOptions(dst map[string]string, changes map[string]any) bool {
	next := maps.Clone(dst)
	for k, v := range changes {
		value, ok := v.(string)
		if k != "theme" || !ok {
			return false
		}
		next[k] = value
	}
	maps.Copy(dst, next)
	return true
}

func TestB31Bridge(t *testing.T) {
	settings := map[string]string{}
	if !applyOptions(settings, map[string]any{"theme": "light"}) {
		t.Fatal("SYS-06 valid property")
	}
	for _, changes := range []map[string]any{
		{"theme": "dark", "unknown": "value"}, {"theme": map[string]string{"nested": "value"}},
	} {
		if applyOptions(settings, changes) || settings["theme"] != "light" || len(settings) != 1 {
			t.Fatal("SYS-06 partial update")
		}
	}
}

var errFrame = errors.New("invalid frame")

func dispatch(frame []byte, authenticated bool, consume func(byte)) error {
	if !authenticated || len(frame) != 1 {
		return errFrame
	}
	consume(frame[0])
	return nil
}

func TestB31Media(t *testing.T) {
	var decoded []byte
	consume := func(v byte) { decoded = append(decoded, v) }
	if dispatch([]byte{1}, true, consume) != nil {
		t.Fatal("NET-09 initial media")
	}
	if !errors.Is(dispatch([]byte{2}, false, consume), errFrame) || !errors.Is(dispatch(nil, true, consume), errFrame) {
		t.Fatal("NET-09 rejected media")
	}
	if dispatch([]byte{3}, true, consume) != nil || !slices.Equal(decoded, []byte{1, 3}) {
		t.Fatal("NET-09 continuity")
	}
}
