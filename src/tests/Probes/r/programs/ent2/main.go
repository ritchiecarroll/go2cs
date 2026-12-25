package main

import (
	"context"
	stdsql "database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
)

// A driver with one table held in memory.
type mem struct{ names []string }

func (m *mem) Open(string) (driver.Conn, error) { return &conn{m}, nil }

type conn struct{ m *mem }

func (c *conn) Prepare(q string) (driver.Stmt, error) { return &stmt{c.m, q}, nil }
func (c *conn) Close() error                          { return nil }
func (c *conn) Begin() (driver.Tx, error) {
	return &tx{c.m, append([]string(nil), c.m.names...)}, nil
}

type tx struct {
	m    *mem
	save []string
}

func (t *tx) Commit() error   { fmt.Println("  driver: commit"); return nil }
func (t *tx) Rollback() error { t.m.names = t.save; fmt.Println("  driver: rollback"); return nil }

type stmt struct {
	m *mem
	q string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }
func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	fmt.Println("  exec:", s.q, args)
	if len(args) == 0 {
		return nil, errors.New("no arguments")
	}
	for _, a := range args {
		s.m.names = append(s.m.names, a.(string))
	}
	return driver.RowsAffected(len(args)), nil
}
func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	fmt.Println("  query:", s.q, args)
	return &rows{names: s.m.names}, nil
}

type rows struct {
	names []string
	at    int
}

func (r *rows) Columns() []string { return []string{"id", "name"} }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.at == len(r.names) {
		return io.EOF
	}
	dest[0], dest[1] = int64(r.at+1), r.names[r.at]
	r.at++
	return nil
}

type user struct {
	ID   int    `sql:"id"`
	Name string `sql:"name"`
}

func list(ctx context.Context, d dialect.ExecQuerier) {
	q, args := sql.Dialect(dialect.SQLite).Select("id", "name").From(sql.Table("users")).OrderBy(sql.Asc("id")).Query()
	rs := &sql.Rows{}
	if err := d.Query(ctx, q, args, rs); err != nil {
		fmt.Println("query:", err)
		return
	}
	defer rs.Close()
	var us []user
	fmt.Println("scan:", sql.ScanSlice(rs, &us), us)
}

func insert(ctx context.Context, d dialect.ExecQuerier, names ...string) {
	b := sql.Dialect(dialect.SQLite).Insert("users").Columns("name")
	for _, n := range names {
		b.Values(n)
	}
	q, args := b.Query()
	var res sql.Result
	err := d.Exec(ctx, q, args, &res)
	if err != nil {
		fmt.Println("insert:", err)
		return
	}
	n, err := res.RowsAffected()
	fmt.Println("inserted", n, err)
}

func main() {
	ctx := context.Background()
	for _, d := range []string{dialect.Postgres, dialect.MySQL, dialect.SQLite} {
		t := sql.Table("users").As("u")
		p := sql.Table("pets").As("p")
		q, args := sql.Dialect(d).Select(t.C("id"), sql.As(sql.Count("*"), "n")).From(t).Join(p).On(t.C("id"), p.C("owner_id")).
			Where(sql.And(sql.EQ(t.C("name"), "a8m"), sql.Or(sql.GT("age", 30), sql.IsNull("age")), sql.HasPrefix("nick", "x%"), sql.In("k", 1, 2, 3))).
			GroupBy(t.C("id")).Having(sql.GT("n", 1)).OrderBy(sql.Desc("n")).Limit(5).Offset(2).Query()
		fmt.Println(d, q, args)
	}
	q, args := sql.Dialect(dialect.Postgres).Update("users").Set("name", "b").Add("age", 1).SetNull("nick").Where(sql.Not(sql.EQ("id", 7))).Query()
	fmt.Println(q, args)
	q, args = sql.Dialect(dialect.Postgres).Delete("users").Where(sql.ExprP("a = ? OR b = ?", 1, "z")).Query()
	fmt.Println(q, args)

	stdsql.Register("mem", &mem{})
	db, err := stdsql.Open("mem", "")
	if err != nil {
		fmt.Println(err)
		return
	}
	drv := sql.OpenDB(dialect.SQLite, db)
	fmt.Println("dialect:", drv.Dialect())
	insert(ctx, drv, "ann", "bob")
	list(ctx, drv)

	t, err := drv.Tx(ctx)
	if err != nil {
		fmt.Println("tx:", err)
		return
	}
	insert(ctx, t, "cid")
	list(ctx, t)
	fmt.Println("rollback:", t.Rollback())
	list(ctx, drv)
	fmt.Println("again:", t.Rollback())

	t, _ = drv.BeginTx(ctx, &sql.TxOptions{})
	own, ok := t.(*sql.Tx)
	fmt.Printf("%T %v\n", t, ok)
	insert(ctx, own, "dee")
	fmt.Println("commit:", own.Commit(), own.Tx != nil)
	list(ctx, drv)

	dbg := dialect.DebugWithContext(drv, func(_ context.Context, a ...any) { fmt.Println("log:", len(a)) })
	t, _ = dbg.Tx(ctx)
	insert(ctx, t, "eve")
	fmt.Println("commit:", t.Commit())
	nop := dialect.NopTx(drv)
	fmt.Println(nop.Commit(), nop.Rollback())
	fmt.Println(drv.Exec(ctx, "INSERT", "bad", nil))
	fmt.Println(drv.Close())
}
