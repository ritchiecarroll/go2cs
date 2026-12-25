package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/migrate"
)

type none struct{}

func (none) Connect(context.Context) (driver.Conn, error) { return nil, errors.New("no db") }
func (none) Driver() driver.Driver                        { return nil }

type User struct {
	ID   int64 `bun:",pk,autoincrement"`
	Name string
}

func main() {
	db := bun.NewDB(sql.OpenDB(none{}), sqlitedialect.New())
	fmt.Println("RESULT", db.NewSelect().Model((*User)(nil)).Where("name = ?", "a").Limit(2).String())
	fmt.Println("RESULT", db.NewInsert().Model(&User{Name: "b"}).String())
	m := migrate.NewMigrations()
	fmt.Println("RESULT", len(m.Sorted()))
}
