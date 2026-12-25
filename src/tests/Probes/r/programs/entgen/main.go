package main

import (
	"context"
	stdsql "database/sql"
	"database/sql/driver"
	"fmt"
	"io"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"example.com/entgen/ent"
	"example.com/entgen/ent/pet"
	"example.com/entgen/ent/user"
)

type mem struct{}

func (mem) Open(string) (driver.Conn, error) { return &conn{}, nil }

type conn struct{ id int64 }

func (c *conn) Prepare(q string) (driver.Stmt, error) { return &stmt{c, q}, nil }
func (c *conn) Close() error                          { return nil }
func (c *conn) Begin() (driver.Tx, error)             { fmt.Println("  begin"); return c, nil }
func (c *conn) Commit() error                         { fmt.Println("  commit"); return nil }
func (c *conn) Rollback() error                       { fmt.Println("  rollback"); return nil }

type stmt struct {
	c *conn
	q string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }
func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	fmt.Println("  exec:", s.q, args)
	s.c.id++
	return res(s.c.id), nil
}

type res int64

func (r res) LastInsertId() (int64, error) { return int64(r), nil }
func (r res) RowsAffected() (int64, error) { return 1, nil }

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	fmt.Println("  query:", s.q, args)
	return &rows{}, nil
}

type rows struct{ done bool }

func (r *rows) Columns() []string { return []string{"id", "age", "name"} }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(d []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	d[0], d[1], d[2] = int64(1), int64(30), "ann"
	return nil
}

func main() {
	ctx := context.Background()
	stdsql.Register("mem", mem{})
	db, _ := stdsql.Open("mem", "")
	db.SetMaxOpenConns(1)
	c := ent.NewClient(ent.Driver(sql.OpenDB(dialect.MySQL, db)))
	defer c.Close()
	u, err := c.User.Create().SetAge(30).SetName("ann").Save(ctx)
	fmt.Println(u, err)
	_, err = c.User.Create().SetAge(-1).Save(ctx)
	fmt.Println(err, ent.IsValidationError(err))
	_, err = c.Pet.Create().Save(ctx)
	fmt.Println(err)
	p, err := c.Pet.Create().SetName("rex").SetOwner(u).Save(ctx)
	fmt.Println(p, err)
	us, err := c.User.Query().Where(user.AgeGT(20), user.HasPetsWith(pet.NameHasPrefix("r"))).Order(ent.Desc(user.FieldName)).Limit(3).All(ctx)
	fmt.Println(len(us), us, err)
	tx, err := c.Tx(ctx)
	if err != nil {
		fmt.Println(err)
		return
	}
	n, err := tx.User.Update().Where(user.NameEQ("ann")).AddAge(1).Save(ctx)
	fmt.Println(n, err)
	fmt.Println(tx.Rollback())
	fmt.Println(c.User.DeleteOneID(1).Exec(ctx))
	fmt.Println(c.Schema.WriteTo(ctx, io.Discard) != nil)
}
