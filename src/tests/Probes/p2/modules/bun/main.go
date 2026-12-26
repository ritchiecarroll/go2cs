package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/migrate"
)

// A driver that prints each query and answers one row for a SELECT.
type drv struct{}
type conn struct{}
type tx struct{}
type rows struct{ n int }

func (drv) Open(string) (driver.Conn, error) { return conn{}, nil }
func (conn) Prepare(q string) (driver.Stmt, error) {
	return nil, errors.New("no prepare")
}
func (conn) Close() error              { return nil }
func (conn) Begin() (driver.Tx, error) { return tx{}, nil }
func (tx) Commit() error               { fmt.Println("COMMIT"); return nil }
func (tx) Rollback() error             { fmt.Println("ROLLBACK"); return nil }
func (conn) ExecContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Result, error) {
	fmt.Println("exec:", q)
	return driver.RowsAffected(1), nil
}
func (conn) QueryContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Rows, error) {
	fmt.Println("query:", q)
	return &rows{}, nil
}
func (*rows) Columns() []string { return []string{"id", "name"} }
func (*rows) Close() error      { return nil }
func (r *rows) Next(d []driver.Value) error {
	if r.n++; r.n > 2 {
		return io.EOF
	}
	d[0], d[1] = int64(r.n), fmt.Sprint("user", r.n)
	return nil
}

type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID    int64  `bun:"id,pk,autoincrement"`
	Name  string `bun:"name,notnull"`
	Posts []*Post `bun:"rel:has-many,join:id=user_id"`
}

type Post struct {
	ID     int64 `bun:",pk"`
	UserID int64
	Title  string
}

func main() {
	sql.Register("print", drv{})
	sqldb, err := sql.Open("print", "")
	if err != nil {
		panic(err)
	}
	db := bun.NewDB(sqldb, pgdialect.New(), bun.WithDiscardUnknownColumns())
	ctx := context.Background()

	_, err = db.NewCreateTable().Model((*User)(nil)).IfNotExists().Exec(ctx)
	fmt.Println("create:", err)

	var users []User
	err = db.NewSelect().Model(&users).Where("name LIKE ?", "user%").OrderExpr("id ASC").Limit(5).Scan(ctx)
	fmt.Println("select:", err, len(users))
	for _, u := range users {
		fmt.Println(u.ID, u.Name)
	}

	one := &User{ID: 1, Name: "O'Brien"}
	_, err = db.NewUpdate().Model(one).Column("name").WherePK().Exec(ctx)
	fmt.Println("update:", err)
	_, err = db.NewDelete().Model(one).WherePK().Exec(ctx)
	fmt.Println("delete:", err)

	err = db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewInsert().Model(&[]Post{{ID: 1, UserID: 1, Title: "a"}, {ID: 2, UserID: 1, Title: "b"}}).On("CONFLICT DO NOTHING").Exec(ctx)
		return err
	})
	fmt.Println("tx:", err)

	migrations := migrate.NewMigrations()
	migrations.Add(migrate.Migration{Name: "20240101", Comment: "first", Up: func(ctx context.Context, m *migrate.Migrator, _ *migrate.Migration) error { return nil }})
	fmt.Println(migrations.Sorted())
}
