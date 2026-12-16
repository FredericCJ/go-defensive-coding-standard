// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package security

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"testing"
)

// This is a local model of a signed binding, not an attestation format.
type binding struct {
	Artifact, Builder, Source, Workflow string
	Digest                              [sha256.Size]byte
}

func message(t *testing.T, b binding) []byte {
	t.Helper()
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func accepted(t *testing.T, want, got binding, data, signature []byte, trusted ed25519.PublicKey) bool {
	t.Helper()
	return ed25519.Verify(trusted, message(t, got), signature) &&
		got == want && sha256.Sum256(data) == got.Digest
}

func TestB16Release(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	artifact := []byte("synthetic release")
	want := binding{"app", "builder/1", "project@rev1", "release@v1", sha256.Sum256(artifact)}
	sig := ed25519.Sign(key, message(t, want))
	for _, tc := range []struct {
		name string
		edit func(*binding)
	}{
		{"artifact", func(b *binding) { b.Artifact = "other" }},
		{"builder", func(b *binding) { b.Builder = "builder/2" }},
		{"source", func(b *binding) { b.Source = "project@rev2" }},
		{"workflow", func(b *binding) { b.Workflow = "test@v1" }},
		{"digest", func(b *binding) { b.Digest = sha256.Sum256(nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := want
			tc.edit(&got)
			if accepted(t, want, got, artifact, ed25519.Sign(key, message(t, got)), pub) {
				t.Fatal("accepted valid signature on wrong binding")
			}
		})
	}
	for _, tc := range []struct {
		name      string
		data, sig []byte
		allow     bool
	}{
		{"valid", artifact, sig, true},
		{"untrusted", artifact, ed25519.Sign(other, message(t, want)), false},
		{"unsigned", artifact, nil, false},
		{"altered-artifact", []byte("changed"), sig, false},
		{"altered-signature", artifact, sig[:len(sig)-1], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if accepted(t, want, want, tc.data, tc.sig, pub) != tc.allow {
				t.Fatal("unexpected promotion decision")
			}
		})
	}
}
