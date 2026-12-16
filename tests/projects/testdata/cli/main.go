// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Command cli encodes a decimal count as two bytes in network byte order.
// Usage errors exit with code 2. Output failures exit with code 1.
package main

import (
	"encoding/binary"
	"io"
	"os"

	"example.org/study/count"
)

func run(args []string, dst io.Writer) int {
	if len(args) != 1 {
		return 2
	}
	value, err := count.Parse(args[0])
	if err != nil {
		return 2
	}
	var wire [2]byte
	binary.BigEndian.PutUint16(wire[:], value)
	n, err := dst.Write(wire[:])
	if err != nil || n != len(wire) {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
