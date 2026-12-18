// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"encoding/json"
	"os"
	"testing"
)

// Compile the published positive example verbatim. Keep the adapter confined
// to the temporary module and exercise real database/sql pool accounting.
func TestRowsIllustration(t *testing.T) {
	data, err := os.ReadFile("../../standard/illustrations/RES.json")
	if err != nil {
		t.Fatal(err)
	}
	var chapter map[string]pair
	if err = json.Unmarshal(data, &chapter); err != nil {
		t.Fatal(err)
	}
	item := chapter["RES-05"]
	if item.Good.Context == nil || item.Language != "go" {
		t.Fatal("missing RES-05 Go example")
	}
	tmp, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := tmp.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	r := &run{tmp: tmp}
	r.write("go.mod", "module handbook.local/rows\n\ngo 1.26.0\n")
	r.write("count.go", *item.Good.Context+item.Good.Code+"\n")
	r.write("count_test.go", rowsContract)
	r.command(t.Context(), ".", "go", "test", "-count=1", "-timeout=10s", ".")
	if r.err != nil {
		t.Fatal(r.err)
	}
}

const rowsContract = `package demo

import (
 "context"
 "database/sql"
 "database/sql/driver"
 "errors"
 "io"
 "testing"
 "time"
)

var late = errors.New("iteration failed")
var cleanup = errors.New("close failed")

type fixture struct {
 extra bool
 iterErr,closeErr error
}

func (f fixture) Driver() driver.Driver { return f }
func (f fixture) Connect(context.Context) (driver.Conn, error) { return f, nil }
func (f fixture) Open(string) (driver.Conn, error) { return f, nil }
func (fixture) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (fixture) Close() error { return nil }
func (fixture) Begin() (driver.Tx, error) { return nil, driver.ErrSkip }
func (f fixture) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
 return &sets{fixture:f},nil
}

type sets struct {
 fixture
 read bool
}

func (*sets) Columns() []string { return []string{"value"} }
func (s *sets) Close() error { return s.closeErr }
func (s *sets) Next(dest []driver.Value) error {
 if s.read {
  if s.iterErr!=nil { return s.iterErr }
  return io.EOF
 }
 s.read=true
 dest[0]=int64(1)
 return nil
}
func (s *sets) HasNextResultSet() bool { return s.extra }
func (s *sets) NextResultSet() error {
 if !s.extra { return io.EOF }
 s.extra=false
 s.read=false
 return nil
}

func TestCount(t *testing.T) {
 for _,f:=range []fixture{{},{extra:true},{iterErr:late},{extra:true,closeErr:cleanup}} {
  t.Run("query",func(t *testing.T) {
   db:=sql.OpenDB(f)
   defer func(){if err:=db.Close();err!=nil{t.Error(err)}}()
   db.SetMaxOpenConns(1)
   rows,err:=db.QueryContext(t.Context(),"fixture")
   if err!=nil { t.Fatal(err) }
   n,err:=count(rows)
   expected:=errors.Join(f.iterErr,f.closeErr)
   if expected==nil {
    if n!=1||err!=nil { t.Fatalf("unexpected count %d, %v",n,err) }
   } else if n!=0 || (f.iterErr!=nil && !errors.Is(err,f.iterErr)) || (f.closeErr!=nil && !errors.Is(err,f.closeErr)) {
    t.Fatalf("partial result or lost failure %d, %v",n,err)
   }
   if db.Stats().InUse!=0 { t.Fatal("connection still held") }
   ctx,cancel:=context.WithTimeout(t.Context(),time.Second)
   defer cancel()
   slot,err:=db.Conn(ctx)
   if err!=nil { t.Fatal(err) }
   if err=slot.Close();err!=nil { t.Fatal(err) }
  })
 }
}
`
