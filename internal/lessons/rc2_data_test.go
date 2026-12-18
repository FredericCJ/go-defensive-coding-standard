// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package lessons checks bounded examples against independent expected outcomes.
package lessons

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"testing"
)

// Footprint checks the allocation plan without exercising a real allocator.
// An empty payload is valid. A zero-width element is outside this protocol.
func footprint(items, width, header, limit uint64) (uint64, bool) {
	if width == 0 || header > limit || items > (limit-header)/width {
		return 0, false
	}
	return items*width + header, true
}

func FuzzRC2Arithmetic(f *testing.F) {
	for _, s := range [][4]uint64{
		{0, 2, 0, 0}, {1, 0, 0, 1}, {8, 4, 3, 35}, {8, 4, 3, 34},
		{1 << 63, 2, 1, 3}, {1, math.MaxUint64, 1, math.MaxUint64},
		{math.MaxUint64, 1, 0, math.MaxUint64}, {0, 1, 5, 4},
	} {
		f.Add(s[0], s[1], s[2], s[3])
	}
	f.Fuzz(func(t *testing.T, n, w, h, capBytes uint64) {
		full := new(big.Int).SetUint64(n)
		full.Mul(full, new(big.Int).SetUint64(w))
		full.Add(full, new(big.Int).SetUint64(h))
		want := w != 0 && full.Cmp(new(big.Int).SetUint64(capBytes)) <= 0
		size, ok := footprint(n, w, h, capBytes)
		if ok != want || ok && size != full.Uint64() || !ok && size != 0 {
			t.Fatalf("size=%d accepted=%t, exact=%s allowed=%t", size, ok, full, want)
		}
	})
}

type ticketKey struct{ Field any }

// Each generated key has a statically comparable type. Its runtime value
// decides whether it is safe to use as a map key.
func ticket(kind, value byte) (ticketKey, bool) {
	var field any
	switch kind % 6 {
	case 0:
		field = value
	case 1:
		field = []byte{value}
	case 2:
		field = [1]byte{value}
	case 3:
		field = [1]any{map[byte]bool{value: true}}
	case 4:
		field = ticketKey{Field: []int(nil)}
	default:
		field = nil
	}
	return ticketKey{Field: field}, kind%6 == 0 || kind%6 == 2 || kind%6 == 5
}

func FuzzRC2Equality(f *testing.F) {
	for i := byte(0); i < 6; i++ {
		f.Add(i, i, byte(0), byte(0))
	}
	f.Add(byte(2), byte(3), byte(2), byte(3))
	f.Fuzz(func(t *testing.T, a, b, x, y byte) {
		left, safeLeft := ticket(a, x)
		right, safeRight := ticket(b, y)
		safe := reflect.ValueOf(left).Comparable() && reflect.ValueOf(right).Comparable()
		if safe != (safeLeft && safeRight) {
			t.Fatal("unexpected dynamic key admission")
		}
		if !safe {
			return
		}
		index := map[ticketKey]bool{left: true}
		want := a%6 == b%6 && (a%6 == 5 || x == y)
		if index[right] != want || (left == right) != want {
			t.Fatal("membership or equality changed")
		}
	})
}

// A classroom counter accepts one non-null unsigned decimal JSON integer
// with at most 64 bytes including framing whitespace.
func oneCount(data []byte) (uint64, bool) {
	if len(data) > 64 {
		return 0, false
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var dst *uint64
	if err := decoder.Decode(&dst); err != nil || dst == nil {
		return 0, false
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return 0, false
	}
	return *dst, true
}

func countGrammar(data []byte) (uint64, bool) {
	raw := bytes.Trim(data, " \n\r\t")
	if len(data) > 64 || len(raw) == 0 || len(raw) > 1 && raw[0] == '0' {
		return 0, false
	}
	for _, c := range raw {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseUint(string(raw), 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func FuzzRC2Framing(f *testing.F) {
	for _, s := range []string{"0", " 1\n", "-0", "1e2", "00", "null", "1 2", "2\x00", "18446744073709551615", "18446744073709551616"} {
		f.Add([]byte(s))
	}
	f.Add(append(bytes.Repeat([]byte{' '}, 63), '1'))
	f.Add(append(bytes.Repeat([]byte{' '}, 64), '1'))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			return
		}
		got, ok := oneCount(data)
		want, valid := countGrammar(data)
		if got != want || ok != valid {
			t.Fatalf("got (%d,%t), want (%d,%t)", got, ok, want, valid)
		}
	})
}

type mark struct {
	id     string
	points uint64
}

// Commit the grade only after validating both fields. Exact field spelling
// and duplicate handling must precede conversion into a map or struct.
func replaceMark(dst *mark, frame []byte) bool {
	if len(frame) > 128 {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(frame))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	var id *string
	var points *uint64
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return false
		}
		switch k {
		case "id":
			if id != nil || dec.Decode(&id) != nil || id == nil {
				return false
			}
		case "points":
			if points != nil || dec.Decode(&points) != nil || points == nil {
				return false
			}
		default:
			return false
		}
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return false
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return false
	}
	if id == nil || *id == "" || points == nil || *points > 100 {
		return false
	}
	*dst = mark{id: *id, points: *points}
	return true
}

func FuzzRC2Decoding(f *testing.F) {
	for i := byte(0); i < 10; i++ {
		f.Add(i, byte(100), byte(3))
	}
	f.Add(byte(0), byte(101), byte(9))
	f.Fuzz(func(t *testing.T, edit, points, student byte) {
		key := strconv.Itoa(int(student))
		id := `"id":"` + key + `"`
		score := `"points":` + strconv.Itoa(int(points))
		rows := []string{
			id + "," + score,
			score + "," + id,
			id,
			score,
			id + "," + score + `,"\u0069d":"9"`,
			id + `,"points":null`,
			id + "," + score + `,"extra":false`,
			id + "," + score + `,"POINTS":0`,
			id + "," + score + `}{`,
			id + "," + score + `,"tail":`,
		}
		mode := int(edit) % len(rows)
		before := mark{id: "prior", points: 42}
		got := before
		ok := replaceMark(&got, []byte("{"+rows[mode]+"}"))
		want := mode < 2 && points <= 100
		if ok != want || !ok && got != before || ok && (got.id != key || got.points != uint64(points)) {
			t.Fatalf("admission=%t published=%+v", ok, got)
		}
	})
}
