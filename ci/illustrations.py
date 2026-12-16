# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Exercise the published illustrations separately from the frozen release study."""
import configparser
import json
from pathlib import Path
import os
import subprocess
import tempfile
import tomllib

os.environ.update(GOWORK="off", GOFLAGS="", GOPROXY="off", GOTOOLCHAIN="local")
compiler = subprocess.check_output(["go", "env", "GOVERSION"], text=True).strip()
pins = json.loads(Path("tools/toolchain.json").read_text())["go"]
if compiler.removeprefix("go") not in pins:
    raise ValueError(compiler)
chapters = Path("standard/illustrations")
cases = {k: v for f in sorted(chapters.glob("*.json")) for k, v in json.loads(f.read_text()).items()}
ids = {k["id"] for k in json.loads(Path("docs/directives.json").read_text())["directives"]}
if cases.keys() != ids:
    raise ValueError(ids ^ cases.keys())


def inspect(language, code):
    if language == "json":
        json.loads(code)
    if language == "toml":
        tomllib.loads(code)
    if language == "ini":
        configparser.ConfigParser(interpolation=None).read_string(code)
    if language == "sh":
        subprocess.run(["sh", "-n"], input=code, text=True, check=True)
    if language == "gomod":
        (root / "sample.mod").write_text(code + "\n")
        subprocess.run(["go", "mod", "edit", "-json", "sample.mod"], cwd=root,
                       check=True, stdout=subprocess.DEVNULL)


# Explicit execution allowlist. Each predicate must distinguish the two published
# excerpts using the same local input. The byte-order contrasts use linux/amd64.
# Never run the entire example tree: it includes races, unbounded waits and I/O.
CONTRACTS = {
    "NAM-03": ("io", """
        failure := func() error { return io.ErrShortWrite }
        return finish(true, failure, func(error) {}) == io.ErrShortWrite
    """),
    "API-02": ("", """
        var s set
        s.add(3)
        return s.seen[3]
    """),
    "API-05": ("", """
        var c counter
        c.increment()
        return c.n == 1
    """),
    "API-06": ("", """
        type label string
        return twice(label("a")) == "aa"
    """),
    "API-07": ("", "return !allowed([]byte{1, 2}, 1)"),
    "CTL-03": ("", "return !canWrite(state(255))"),
    "CTL-04": ("", """
        var head *node
        for range 65 { head = &node{head} }
        return !valid(head)
    """),
    "CTL-05": ("", """
        _, err := tag(nil)
        return err != nil
    """),
    "CTL-08": ("", """
        calls := 0
        fail := failed(true, func() bool { calls++; return true })
        return fail && calls == 1
    """),
    "ERR-02": ("", """
        _, err := name(42)
        return err != nil
    """),
    "ERR-03": ("", """
        _, err := count("bad")
        return err != nil
    """),
    "ERR-04": ("context fmt", 'return canceled(fmt.Errorf("wrapped: %w", context.Canceled))'),
    "ERR-05": ("errors io", """
        err := load(func() error { return io.ErrUnexpectedEOF })
        return errors.Is(err, io.ErrUnexpectedEOF)
    """),
    "NUM-01": ("", "return byteCount([4]byte{0, 0, 1, 0}) == 256"),
    "NUM-02": ("", """
        _, ok := count(-1)
        return !ok
    """),
    "NUM-03": ("", "return !fits(65536, 65536, 1024)"),
    "NUM-04": ("", """
        _, ok := flag(8)
        return !ok
    """),
    "NUM-05": ("math", "return !ratioOK(math.NaN())"),
    "NUM-06": ("", """
        _, ok := delay(1 << 58)
        return !ok
    """),
    "NUM-07": ("", "return mode == 0o640 && batch == 10"),
    "DAT-01": ("", """
        v, ok := initial("Émile")
        return ok && v == "É"
    """),
    "DAT-02": ("", """
        rows := positive([]int{-2, 3})
        return len(rows) == 1 && rows[0] == 3
    """),
    "DAT-03": ("", """
        var frames [][]byte
        b := []byte{1}
        save(&frames, b)
        b[0] = 2
        return frames[0][0] == 1
    """),
    "DAT-04": ("", 'return quota(map[string]int{"a": 0}, "a") == 0'),
    "DAT-05": ("", """
        rows := []row{{true}}
        clearFlags(rows)
        return !rows[0].dirty
    """),
    "DAT-06": ("", """
        _, present := last(nil)
        return !present
    """),
    "DAT-07": ("", """
        a, b := "customer", "customer"
        return same(&a, &b) && !same(nil, nil)
    """),
    "RES-06": ("bytes", """
        r := bytes.NewReader(make([]byte, 4098))
        _, err := report(r)
        return err != nil && r.Len() == 1
    """),
    "CTX-04": ("context", """
        ctx := context.WithValue(context.Background(), "id", "foreign")
        _, ok := requestID(ctx)
        return !ok
    """),
    "INP-01": ("", "return !valid(900, 600)"),
    "INP-02": ("", """
        frame := []byte{1, 2, 3}
        _, ok := payload(frame[:1])
        return !ok
    """),
    "INP-03": ("encoding/json strings", 'return !single(json.NewDecoder(strings.NewReader("true false")))'),
    "INP-04": ("", "return encode(0x1234) == [3]byte{1, 0x12, 0x34}"),
    "INP-06": ("", """
        s := span{1, 2}
        err := s.set(5, 3)
        return err != nil && s.lo == 1 && s.hi == 2
    """),
    "SEC-01": ("", 'return !canRead(principal{true, map[string]bool{"A": true}}, invoice{"B"})'),
    "SEC-08": ("", 'return !forBilling(verifiedClaims{"alex", "helpdesk"})'),
    "SEC-10": ("", """
        s := stock{left: 2, done: make(map[string]bool)}
        return s.reserve("order") && s.reserve("order") && s.left == 1
    """),
    "SEC-13": ("time", """
        now := time.Unix(0, 0)
        v := version{[32]byte{1}}
        scan := verdict{true, currentPolicy, [32]byte{2}, now, now.Add(time.Hour)}
        return !release(v, scan, now)
    """),
    "NET-01": ("", "return catalogClient().Timeout > 0"),
    "NET-02": ("", 'return !peer().InsecureSkipVerify && peer().ServerName == "orders.example.org"'),
    "NET-03": ("net/http", "return check(&http.Response{StatusCode: 503, Body: http.NoBody}) != nil"),
    "NET-05": ("", """
        o := Order{ID: "17"}
        return attempt(o, 1) == attempt(o, 2)
    """),
    "NET-07": ("crypto/tls net/http", """
        fromIngress = func(*tls.ConnectionState) bool { return false }
        req := &http.Request{Header: make(http.Header)}
        req.Header.Set("X-Real-IP", "192.0.2.1")
        _, err := clientIP(req)
        return err == errPeer
    """),
    "NET-09": ("errors", """
        errTag := errors.New("bad tag")
        authenticate = func([]byte) ([]byte, error) { return nil, errTag }
        called := false
        decode = func([]byte) { called = true }
        return deliver([]byte{1}) == errTag && !called
    """),
    "SYS-05": ("", 'return run(&Cache{}, "Refresh") == errAction'),
    "SYS-07": ("strings", r"""
        _, embedded := label("a\x00b")
        _, full := label(strings.Repeat("a", 32))
        return !embedded && !full
    """),
    "MEM-01": ("", """
        _, err := packet(1 << 62)
        return err == errSize
    """),
    "MEM-02": ("bufio strings", """
        token := []byte("a")
        s := bufio.NewScanner(strings.NewReader("a"))
        s.Split(func(data []byte, eof bool) (int, []byte, error) {
            return len(data), token, nil
        })
        if !s.Scan() { panic("scanner setup failed") }
        var lines [][]byte
        remember(s, &lines)
        token[0] = 'b'
        return string(lines[0]) == "a"
    """),
    "MEM-06": ("bytes", """
        buf := bytes.NewBuffer(make([]byte, 0, 128<<10))
        return recycle(buf).Cap() <= 64<<10
    """),
    "MEM-07": ("", """
        buf := []byte("secret")
        reset(buf[:1])
        return buf[5] == 0
    """),
    "MEM-08": ("", """
        q := queue{freeBytes: 7}
        return !q.admit(8) && q.admit(7) && q.freeBytes == 0 && q.jobs == 1
    """),
}

# Negative examples here must produce the particular documented fault.
EXPECTED_PANICS = {
    "API-02": "assignment to entry in nil map",
    "API-06": "interface conversion",
    "CTL-05": "missing tag",
    "ERR-02": "interface conversion",
    "DAT-06": "index out of range",
}


def test_contrasts(root):
    packages = []
    for key, (imports, body) in CONTRACTS.items():
        for side in ("bad", "good"):
            package = key.lower() + side
            packages.append("./" + package)
            test = 'package demo\nimport "testing"\n'
            test += "".join(f'import "{name}"\n' for name in imports.split())
            if side == "bad" and key in EXPECTED_PANICS:
                test += 'import "fmt"\nimport "strings"\n'
                assertion = """
                    defer func() {
                        fault := recover()
                        if !strings.Contains(fmt.Sprint(fault), "%s") {
                            t.Fatalf("unexpected panic result %%v", fault)
                        }
                    }()
                    illustrationHolds()
                """ % EXPECTED_PANICS[key]
            else:
                want = str(side == "good").lower()
                assertion = f'if illustrationHolds() != {want} {{ t.Fatal("expected {want}") }}'
            test += f"func illustrationHolds() bool {{\n{body}\n}}\n"
            test += f"func TestContrast(t *testing.T) {{\n{assertion}\n}}\n"
            (root / package / "behavior_test.go").write_text(test)
    subprocess.run(["go", "test", "-timeout=10s", "-count=1", *packages],
                   cwd=root, check=True, timeout=300)


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    (root / "go.mod").write_text(f"module handbook.local\n\ngo {compiler[2:].rsplit('.', 1)[0]}.0\n")
    (root / "codec").mkdir()
    (root / "codec/codec.go").write_text("package codec\nconst Size = 4\n")
    builds = rejected = records = 0
    for key, case in cases.items():
        for side in ("bad", "good"):
            entry = case[side]
            code = entry["code"]
            if case["language"] != "go":
                inspect(case["language"], code)
                records += 1
                continue
            directory = root / (key.lower() + side)
            directory.mkdir()
            context = entry.get("context", case.get("context", "package demo\n"))
            path = directory / "example.go"
            path.write_text(context + code + "\n")
            if "reject" in entry:
                check = subprocess.run(["go", "build", "."], cwd=directory, capture_output=True, text=True)
                if not check.returncode or entry["reject"] not in check.stderr:
                    raise ValueError((key, check.stderr))
                path.unlink()
                rejected += 1
                continue
            if side == "good":
                formatted = subprocess.check_output(["gofmt"], input=(code + "\n").encode()).decode()
                if formatted != code + "\n":
                    raise ValueError(f"{key} corrected example differs from gofmt\n{formatted}")
            builds += 1
    # Compile without running initializers, network calls or deliberately blocking examples.
    subprocess.run(["go", "build", "./..."], check=True, cwd=root)
    for side in ("bad", "good"):
        directory = root / ("err-06" + side)
        (directory / "contract_test.go").write_text(
            'package demo\nimport "testing"\nfunc TestContract(t *testing.T) {\n'
            'if validate(false) == nil { t.Fatal("failure incorrectly succeeded") }\n'
            'if validate(true) != nil { t.Fatal("typed nil escaped") }\n}\n')
        check = subprocess.run(["go", "test", "-count=1", "."], cwd=directory,
                               text=True, capture_output=True, timeout=120)
        if side == "bad":
            if check.returncode != 1 or "typed nil escaped" not in check.stdout:
                raise ValueError(check.stdout + check.stderr)
        else:
            check.check_returncode()
    test_contrasts(root)
    print(f"{compiler} PASS {len(cases)} pairs, {builds} compiled, {rejected} expected compile errors, "
          f"{records} non-Go illustrations, {len(CONTRACTS) + 1} behavioral contrasts including ERR-06")
