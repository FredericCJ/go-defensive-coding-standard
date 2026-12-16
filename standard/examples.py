#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""B02. Format-check the published Go excerpts and compile them with their context."""

import json
import os
from pathlib import Path
import re
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[1]
# These definitions give isolated excerpts their missing types and contracts.
# The compilation probe never initiates requests or executes the examples.
PRELUDE = '''// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package excerpts

import (
    "context"
    "database/sql"
    "encoding/binary"
    "errors"
    "fmt"
    "io"
    "slices"
    "strconv"
    "sync"
    "time"
)

const (
    headerSize = 2
    maxPayload = 1024
)
type status int
const (
    idle status = iota
    running
)

type Writer struct{}
type Job int

func (*Writer) Flush() error { return nil }
func process(Job) {}
func start() error { return nil }
func consume([]byte) error { return nil }

var (
    ErrShortFrame = errors.New("short frame")
    ErrLength = errors.New("invalid length")
    ErrBusy = errors.New("busy")
    ErrInvalidState = errors.New("invalid state")
    ErrBatchSize = errors.New("invalid batch size")
)
'''
SIGNATURES = {
    "CTL": "func dispatch(state status) error",
    "INP": "func parse(frame []byte) error",
    "SEC": "func device(ctx context.Context, db *sql.DB, id int) (string, error)",
    "NET": "func receive(body io.Reader) ([]byte, error)",
    "GOV": "func closeReadOnly(f io.Closer)",
}


def main():
    source = (ROOT / "docs/standard.md").read_text(encoding="utf-8")
    blocks = [PRELUDE]
    seen = set()
    for chapter in source.split("\n## ")[1:]:
        key = chapter[:3]
        for excerpt in re.findall(r"^```go\n(.*?)^```$", chapter, re.S | re.M):
            result = subprocess.run(
                ["gofmt"], input=excerpt.encode("utf-8"), stdout=subprocess.PIPE, check=True,
            )
            if result.stdout != excerpt.encode("utf-8"):
                raise ValueError(f"Unformatted excerpt in chapter {key}")
            if key in SIGNATURES:
                excerpt = SIGNATURES[key] + " {\n" + excerpt + "}\n"
            blocks.append(excerpt)
            seen.add(key)
    expected = set("FMT NAM DOC API CTL ERR NUM DAT RES CON CTX INP SEC NET GOV MEM".split())
    if seen != expected or len(blocks) != len(expected) + 1:
        raise ValueError(f"Unexpected Go excerpt inventory {sorted(seen)}")
    env = dict(os.environ, GOWORK="off", GOPROXY="off", GOTOOLCHAIN="local", GOFLAGS="")
    version = subprocess.check_output(["go", "env", "GOVERSION"], env=env, text=True).strip()
    pins = json.loads((ROOT / "tools/toolchain.json").read_text(encoding="utf-8"))
    if version.removeprefix("go") not in pins["go"]:
        raise ValueError(f"Unapproved Go toolchain {version}")
    with tempfile.TemporaryDirectory() as directory:
        file = Path(directory) / "excerpts.go"
        file.write_text("\n".join(blocks), encoding="utf-8")
        subprocess.run(["go", "build", file.name], cwd=directory, env=env, check=True)
    print(f"B02 {version} PASS {len(seen)} published Go excerpts formatted and compiled")


if __name__ == "__main__":
    main()
