// The sample program for github.com/mattn/go-sqlite3 v1.14.55. It names nothing of the package, as most programs that use the driver do:
// a table in memory, an error of SQLite's own, and a file with 20,000 rows, an index, a sum over every row and 1,000 lookups.
package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

func must(step string, err error) {
	if err != nil {
		fmt.Println(step+":", err)
		os.Exit(1)
	}
}

func inMemory() {
	db, err := sql.Open("sqlite3", ":memory:")
	must("open", err)
	defer db.Close()

	_, err = db.Exec("create table t(id integer primary key, name text unique, score real, raw blob)")
	must("create", err)
	res, err := db.Exec("insert into t(name, score, raw) values ('alpha', 1.5, x'00ff'), ('beta', 2.25, null), ('gamma', -3, x'')")
	must("insert", err)
	n, _ := res.RowsAffected()
	id, _ := res.LastInsertId()
	fmt.Println("inserted", n, "last", id)

	_, err = db.Exec("insert into t(name) values (?)", "beta")
	fmt.Println("again:", err)

	var version string
	must("version", db.QueryRow("select sqlite_version()").Scan(&version))
	fmt.Println("sqlite", version)

	rows, err := db.Query("select id, name, score, raw from t where score > ? order by score desc", -10)
	must("query", err)
	defer rows.Close()

	for rows.Next() {
		var id int
		var name string
		var score float64
		var raw []byte
		must("scan", rows.Scan(&id, &name, &score, &raw))
		fmt.Println(id, name, score, raw, raw == nil)
	}
	must("rows", rows.Err())
}

func inAFile() {
	dir, err := os.MkdirTemp("", "sqlite3sample-")
	must("tempdir", err)
	defer os.RemoveAll(dir)

	db, err := sql.Open("sqlite3", filepath.Join(dir, "sample.db")+"?_journal_mode=WAL")
	must("open", err)
	defer db.Close()

	_, err = db.Exec("create table t(id integer primary key, k integer, v text, f real)")
	must("create", err)
	tx, err := db.Begin()
	must("begin", err)
	insert, err := tx.Prepare("insert into t(k, v, f) values (?, ?, ?)")
	must("prepare", err)

	for i := range 20000 {
		_, err = insert.Exec(i%1000, fmt.Sprintf("value %d", i), float64(i)/8)
		must("insert", err)
	}
	must("commit", tx.Commit())
	_, err = db.Exec("create index tk on t(k)")
	must("index", err)

	var count int64
	var sum float64
	must("sum", db.QueryRow("select count(*), sum(f) from t").Scan(&count, &sum))
	fmt.Printf("rows %d sum %.3f\n", count, sum)

	var found int64
	for k := range 1000 {
		var n int64
		must("lookup", db.QueryRow("select count(*) from t where k = ?", k).Scan(&n))
		found += n
	}
	fmt.Println("found", found)

	tx, err = db.Begin()
	must("begin", err)
	_, err = tx.Exec("delete from t")
	must("delete", err)
	must("rollback", tx.Rollback())
	must("count", db.QueryRow("select count(*) from t").Scan(&count))
	fmt.Println("after a rollback", count)
}

func main() {
	inMemory()
	inAFile()
}
