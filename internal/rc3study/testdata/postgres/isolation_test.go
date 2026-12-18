// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package postgres tests one cross-row invariant on a private, disposable
// PostgreSQL cluster. The launcher mounts only this test binary.
package postgres

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

type session struct {
	input  io.WriteCloser
	output *bufio.Scanner
}

// All commands are fixed study literals. Use a private socket and explicit
// user and database names, ignoring startup files and external services.
func connect(ctx context.Context, t *testing.T) session {
	t.Helper()
	cmd := exec.CommandContext(ctx, "psql", "-X", "-qAt", "-h", "/tmp", "-d", "postgres", "-U", "postgres", "-v", "ON_ERROR_STOP=off")
	cmd.WaitDelay = 2 * time.Second
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := in.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		if waitErr := cmd.Wait(); waitErr != nil {
			t.Error(waitErr)
		}
	})
	return session{in, bufio.NewScanner(out)}
}

func (s session) query(t *testing.T, statement string) (string, string) {
	t.Helper()
	if _, err := fmt.Fprintln(s.input, statement+";\n\\echo end :SQLSTATE"); err != nil {
		t.Fatal(err)
	}
	var values []string
	for s.output.Scan() {
		line := s.output.Text()
		if state, ok := strings.CutPrefix(line, "end "); ok {
			return strings.Join(values, ","), state
		}
		if len(values) > 8 {
			t.Fatal("unbounded study response")
		}
		values = append(values, line)
	}
	t.Fatalf("incomplete PostgreSQL response: %v", s.output.Err())
	return "", ""
}

func (s session) expect(t *testing.T, stmt, want string) {
	t.Helper()
	if got, state := s.query(t, stmt); state != "00000" || got != want {
		t.Fatalf("%s produced %q (%s), want %q", stmt, got, state, want)
	}
}

func cluster(ctx context.Context, t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	cmd := exec.CommandContext(ctx, "initdb", "-D", "db", "-U", "postgres", "-A", "trust", "--locale=C", "-E", "UTF8")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("initdb: %v %s", err, out)
	}
	// The temporary directory is private and has no TCP listener.
	const options = "-c listen_addresses='' -c statement_timeout=5000 -k /tmp"
	start := exec.CommandContext(ctx, "pg_ctl", "-D", "db", "-l", "server.log", "-o", options, "-w", "start")
	if out, err := start.CombinedOutput(); err != nil {
		t.Fatalf("start: %v %s", err, out)
	}
	t.Cleanup(func() {
		stop := exec.CommandContext(ctx, "pg_ctl", "-D", "db", "-m", "fast", "-w", "stop")
		if out, err := stop.CombinedOutput(); err != nil {
			t.Errorf("stop: %v %s", err, out)
		}
	})
}

const leaveSecond = "UPDATE rota SET on_call=false WHERE id=2 AND (SELECT count(*) FROM rota WHERE on_call) > 1 RETURNING id"

const countOnCall = "SELECT count(*) FROM rota WHERE on_call"

func TestSQLWriteSkew(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	cluster(ctx, t)
	a, b := connect(ctx, t), connect(ctx, t)
	a.expect(t, "SHOW server_version_num", "180007")
	a.expect(t, "CREATE TABLE rota (id int PRIMARY KEY, on_call boolean NOT NULL)", "")
	for _, level := range []string{"REPEATABLE READ", "SERIALIZABLE"} {
		a.expect(t, "TRUNCATE rota", "")
		a.expect(t, "INSERT INTO rota VALUES (1,true),(2,true)", "")
		begin := "BEGIN ISOLATION LEVEL " + level
		for _, c := range []session{a, b} {
			c.expect(t, begin, "")
			c.expect(t, "SHOW transaction_isolation", strings.ToLower(level))
			c.expect(t, countOnCall, "2")
		}
		a.expect(t, "UPDATE rota SET on_call=false WHERE id=1 RETURNING id", "1")
		a.expect(t, "COMMIT", "")
		changed, state := b.query(t, leaveSecond)
		if state == "00000" {
			if changed != "2" {
				t.Fatalf("changed %q", changed)
			}
			_, state = b.query(t, "COMMIT")
		} else {
			b.expect(t, "ROLLBACK", "")
		}
		if level == "REPEATABLE READ" {
			if state != "00000" {
				t.Fatalf("unexpected abort %s", state)
			}
			a.expect(t, countOnCall, "0")
			t.Log("repeatable-read both commits accepted, remaining=0")
			continue
		}
		if state != "40001" {
			t.Fatalf("want serialization failure, got %s", state)
		}
		b.expect(t, begin, "")
		b.expect(t, countOnCall, "1")
		// Re-evaluating the decision denies the second departure.
		b.expect(t, leaveSecond, "")
		b.expect(t, "COMMIT", "")
		a.expect(t, "SELECT id FROM rota WHERE on_call", "2")
		t.Log("serializable SQLSTATE=40001, whole decision retried, remaining=1")
	}
}

// The two sessions stand for a transaction and an unrelated pool call.
// A successful rollback cannot undo the unrelated session's statement.
func TestSQLScope(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	cluster(ctx, t)
	a, b := connect(ctx, t), connect(ctx, t)
	a.expect(t, "CREATE TABLE journal (entry int PRIMARY KEY)", "")
	for _, arm := range []struct {
		writer session
		want   string
	}{{b, "2"}, {a, ""}} {
		a.expect(t, "TRUNCATE journal", "")
		a.expect(t, "BEGIN", "")
		a.expect(t, "INSERT INTO journal VALUES (1) RETURNING entry", "1")
		arm.writer.expect(t, "INSERT INTO journal VALUES (2) RETURNING entry", "2")
		a.expect(t, "ROLLBACK", "")
		b.expect(t, "SELECT entry FROM journal", arm.want)
	}
	t.Log("rollback left the other session's entry, same-session control left none")
}
