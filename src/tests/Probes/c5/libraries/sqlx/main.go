package main

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/jmoiron/sqlx/types"
)

type Person struct {
	FirstName string `db:"first_name"`
	LastName  string `db:"last_name"`
	Email     sql.NullString
	Added     time.Time      `db:"added"`
	Meta      types.JSONText `db:"meta"`
	Address   `db:"addr"`
}

type Address struct{ City, Zip string }

func main() {
	mdb, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	fmt.Println(err)
	db := sqlx.NewDb(mdb, "postgres")
	at := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	cols := []string{"first_name", "last_name", "email", "added", "meta", "addr.city", "addr.zip"}
	mock.ExpectQuery("SELECT * FROM person WHERE first_name=$1").WithArgs("Jason").WillReturnRows(sqlmock.NewRows(cols).AddRow("Jason", "Moiron", "j@x", at, []byte(`{"a":1}`), "NY", "1").AddRow("Jason", "Two", nil, at, []byte(`null`), "LA", "2"))
	var people []Person
	fmt.Println(db.Select(&people, "SELECT * FROM person WHERE first_name=$1", "Jason"), len(people))
	fmt.Printf("%+v\n%+v\n", people[0], people[1])
	mock.ExpectQuery("SELECT * FROM person LIMIT 1").WillReturnRows(sqlmock.NewRows(cols))
	var one Person
	fmt.Println(db.Get(&one, "SELECT * FROM person LIMIT 1"))
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO person (first_name, last_name, email) VALUES ($1, $2, $3)").WithArgs("Bin", "Smuth", nil).WillReturnResult(sqlmock.NewResult(3, 1))
	mock.ExpectCommit()
	tx := db.MustBegin()
	res, err := tx.NamedExec("INSERT INTO person (first_name, last_name, email) VALUES (:first_name, :last_name, :email)", &Person{FirstName: "Bin", LastName: "Smuth"})
	id, _ := res.LastInsertId()
	fmt.Println(id, err, tx.Commit())
	q, args, err := sqlx.In("SELECT * FROM users WHERE level IN (?) AND x = ?;", []int{4, 6, 7}, "y")
	fmt.Println(q, args, err, db.Rebind(q))
	q, args, err = sqlx.Named("a = :a AND b = :b::text AND t = '10::00' AND c = :c.d", map[string]any{"a": 1, "b": "2", "c.d": 3})
	fmt.Println(q, args, err)
	mock.ExpectQuery("SELECT * FROM place").WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, []byte("x")).AddRow(2, "y").RowError(1, errors.New("row broke")))
	rows, err := db.Queryx("SELECT * FROM place")
	for rows.Next() {
		m := map[string]any{}
		fmt.Println(rows.MapScan(m), m)
	}
	fmt.Println(rows.Err(), err)
	mock.ExpectQuery("SELECT nope").WillReturnRows(sqlmock.NewRows([]string{"nope"}).AddRow(1))
	fmt.Println(db.Get(&one, "SELECT nope"))
	_, err = db.Exec("DROP TABLE x")
	fmt.Println(err)
	mock.ExpectPing()
	fmt.Println(mock.ExpectationsWereMet())
	u := sq.Select("*").From("users").Join("emails USING (email_id)").Where(sq.Eq{"deleted_at": nil, "id": []int{1, 2}}).Where(sq.Or{sq.Gt{"age": 18}, sq.Like{"name": "%x%"}, sq.Expr("f(?) = ?", 1, sq.Expr("g(?)", 2))}).GroupBy("a").Having("count(*) > ?", 3).OrderBy("b DESC").Limit(5).Offset(2).PlaceholderFormat(sq.Dollar)
	s, a, err := u.ToSql()
	fmt.Println(s, a, err)
	s, a, err = sq.Insert("users").Columns("name", "age").Values("moe", 13).Values("larry", sq.Expr("? + 5", 12)).Suffix("RETURNING id").ToSql()
	fmt.Println(s, a, err)
	s, a, err = sq.Update("t").SetMap(map[string]any{"b": 1, "a": sq.Case("status").When("1", "'x'").Else("?")}).Where("id = ?", 9).ToSql()
	fmt.Println(s, a, err)
	s, a, err = sq.Delete("t").Where(sq.NotEq{"a": "x"}).ToSql()
	fmt.Println(s, a, err)
	_, _, err = sq.Select().From("x").ToSql()
	fmt.Println(err)
	var v driver.Value
	v, err = types.JSONText(`{bad`).Value()
	fmt.Println(v, err)
}
