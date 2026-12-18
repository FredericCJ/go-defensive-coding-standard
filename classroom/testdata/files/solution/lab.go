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
	frame, err := readFrame(r)
	if err != nil {
		return 0, err
	}
	dec := json.NewDecoder(bytes.NewReader(frame))
	if err = expect(dec, json.Delim('{')); err != nil {
		return 0, err
	}
	if err = expect(dec, "pages"); err != nil {
		return 0, err
	}
	var count int
	if err = dec.Decode(&count); err != nil {
		return 0, err
	}
	if count < 1 || count > 999 {
		return 0, errors.New("page count out of range")
	}
	if err = expect(dec, json.Delim('}')); err != nil {
		return 0, err
	}
	if _, err = dec.Token(); !errors.Is(err, io.EOF) {
		return 0, errors.New("trailing input")
	}
	return count, nil
}

func expect(dec *json.Decoder, want json.Token) error {
	got, err := dec.Token()
	if err != nil {
		return err
	}
	if got != want {
		return errors.New("unexpected JSON token")
	}
	return nil
}

func readFrame(r io.Reader) ([]byte, error) {
	var buf [maxBytes + 1]byte
	used := 0
	for idle := 0; idle < 3; {
		n, err := r.Read(buf[used:])
		used += n
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if used > maxBytes {
			return nil, errors.New("order too large")
		}
		if errors.Is(err, io.EOF) {
			return buf[:used], nil
		}
		if n == 0 {
			idle++
		} else {
			idle = 0
		}
	}
	return nil, io.ErrNoProgress
}
