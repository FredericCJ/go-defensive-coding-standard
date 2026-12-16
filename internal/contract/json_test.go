// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package contract

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDecode(t *testing.T) {
	var result map[string]any
	for _, input := range []string{
		"", "{} 1", "{", "null x", "{\"a\":[}", "{\"a\":NaN}", "\"\xff\"",
		`{"a":[{"k":0,"\u006b":1}]}`, strings.Repeat("[", maxDepth+1) + "0" + strings.Repeat("]", maxDepth+1),
	} {
		if Decode([]byte(input), &result) == nil {
			t.Errorf("accepted %q", input)
		}
	}
	if err := Decode([]byte(`{"n":9007199254740993,"ok":[{"k":1},{"k":2}]}`), &result); err != nil {
		t.Fatal(err)
	}
	if result["n"] != json.Number("9007199254740993") {
		t.Fatalf("lost precision: %v", result)
	}
	if Decode([]byte(`{"extra":true}`), &struct{}{}) == nil {
		t.Fatal("unknown field accepted")
	}
}

func FuzzDecode(f *testing.F) {
	for _, s := range []string{`{"x":0}`, `{"x":0,"x":1}`, "[1,null,true]", "null 1", "456.780", "\xff"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var x any
		if Decode(data, &x) == nil && (!json.Valid(data) || !utf8.Valid(data)) {
			t.Fatal("accepted invalid encoding")
		}
	})
}
