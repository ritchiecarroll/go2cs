// A program that names the driver's package: its error type, a hook on each connection, and a Go function that SQLite calls.
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mattn/go-sqlite3"
)

func main() {
	sql.Register("sqlite3_ext", &sqlite3.SQLiteDriver{ConnectHook: func(c *sqlite3.SQLiteConn) error {
		return c.RegisterFunc("shout", func(s string, n int64) string { return strings.ToUpper(s) + strings.Repeat("!", int(n)) }, true)
	}})
	db, err := sql.Open("sqlite3_ext", ":memory:")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("create table t(id integer primary key, name text unique); insert into t(name) values ('wren'), ('heron')"); err != nil {
		panic(err)
	}
	rows, err := db.Query("select id, shout(name, id) from t order by id")
	if err != nil {
		panic(err)
	}
	for rows.Next() {
		var id int
		var s string
		if err = rows.Scan(&id, &s); err != nil {
			panic(err)
		}
		fmt.Println(id, s)
	}
	rows.Close()
	_, err = db.Exec("insert into t(name) values ('wren')")
	var se sqlite3.Error
	fmt.Println(errors.As(err, &se), se.Code == sqlite3.ErrConstraint, se.ExtendedCode == sqlite3.ErrConstraintUnique, se)
	v, n, _ := sqlite3.Version()
	fmt.Println(v, n)
}
