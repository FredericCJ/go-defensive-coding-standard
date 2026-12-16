#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
"""Isolate standard library compatibility checks from ordinary compilation."""

import os
from pathlib import Path
import tempfile

from run import run

PROBE = """package probe

import "bytes"

func hasSeparator(input []byte) bool {
	_, _, ok := bytes.Cut(input, []byte("."))
	return ok
}
"""


def main():
    os.environ.update(GOTOOLCHAIN="local", GOFLAGS="", GOWORK="off",
                      GOPROXY="off", GOENV="off", GOMAXPROCS="4")
    with tempfile.TemporaryDirectory(prefix="versions-") as tmp:
        folder = Path(tmp)
        compiler = run(folder, "go", "env", "GOVERSION")
        manifest = folder / "go.mod"
        source = folder / "probe.go"
        manifest.write_text("module example.org/probe\n\ngo 1.26.0\n")
        source.write_text(PROBE)
        run(folder, "go", "test", "./...")
        source.write_text(PROBE.replace("bytes.Cut(", "bytes.CutLast("))
        if compiler.startswith("go1.26."):
            run(folder, "go", "build", "./...", fail_with="undefined: bytes.CutLast")
        elif compiler.startswith("go1.27."):
            run(folder, "go", "build", "./...")
            run(folder, "go", "test", "./...", fail_with="bytes.CutLast requires go1.27")
            manifest.write_text("module example.org/probe\n\ngo 1.27.0\n")
            run(folder, "go", "test", "./...")
        else:
            raise SystemExit("Unsupported compiler " + compiler)
        print("PASS library version probe", compiler)


if __name__ == "__main__":
    main()
