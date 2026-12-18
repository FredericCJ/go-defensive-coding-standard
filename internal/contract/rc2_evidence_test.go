// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contract

import (
	"encoding/json"
	"strings"
	"testing"
)

// Keep a valid pair of generated names as a near miss for every decoded
// duplicate. Nesting counts the object and each array wrapping that object.
func FuzzRC2Evidence(f *testing.F) {
	for _, depth := range []byte{0, 1, 126, 127, 128, 129, 255} {
		f.Add("header", depth, byte(0))
		f.Add("a\n\\", depth, byte(1))
	}
	f.Add("呼称", byte(3), byte(2))
	f.Add("note", byte(3), byte(3))
	// Retain the input saved when a Go 1.27.5 fuzz worker exited unexpectedly.
	f.Add("\xff\xff\xff\x80", byte(111), byte(144))
	f.Fuzz(func(t *testing.T, suffix string, depth, mode byte) {
		if len(suffix) > 128 {
			return
		}
		key, err := json.Marshal("id" + suffix)
		if err != nil {
			t.Fatal(err)
		}
		alias := `"\u0069d` + string(key[3:])
		if mode&1 == 0 {
			alias = `"x` + alias[1:]
		}
		frame := strings.Repeat("[", int(depth)) + "{" + string(key) + ":9007199254740993," + alias + ":0}" + strings.Repeat("]", int(depth))
		if mode&2 != 0 {
			frame = strings.Replace(frame, "id", "i\xff", 1)
		}
		if mode&4 != 0 {
			frame += " null"
		}
		var value any
		err = Decode([]byte(frame), &value)
		valid := mode&7 == 0 && depth < 128
		if (err == nil) != valid {
			t.Fatalf("depth=%d mode=%d valid=%t err=%v", depth, mode, valid, err)
		}
		if !valid {
			return
		}
		for range depth {
			row, ok := value.([]any)
			if !ok || len(row) != 1 {
				t.Fatal("changed array shape")
			}
			value = row[0]
		}
		var first string
		if err = json.Unmarshal(key, &first); err != nil {
			t.Fatal(err)
		}
		row, ok := value.(map[string]any)
		if !ok || len(row) != 2 || row[first] != json.Number("9007199254740993") || row["x"+first] != json.Number("0") {
			t.Fatal("field identity or integer precision lost")
		}
	})
}
