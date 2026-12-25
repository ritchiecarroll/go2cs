package main

import (
	"fmt"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
)

func main() {
	t := sql.Table("users")
	q, args := sql.Dialect(dialect.Postgres).Select("id", "name").From(t).Where(sql.And(sql.EQ("name", "a"), sql.GT("age", 3))).Limit(5).Query()
	fmt.Println(q, args)
	s := sql.Select("*").From(sql.Table("pets"))
	sql.FieldIn("id", 1, 2, 3)(s)
	fmt.Println(s.Query())
}
