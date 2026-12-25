package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Row struct {
	ID   int32
	Name string `db:"full_name"`
}

var port = regexp.MustCompile(`:\d{4,5}\b`)

func main() {
	for _, k := range os.Environ() {
		if len(k) > 2 && k[:2] == "PG" {
			os.Unsetenv(regexp.MustCompile("=.*").ReplaceAllString(k, ""))
		}
	}
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := l.Addr().String()
	l.Close()
	url := "postgres://jack:secret@" + addr + "/mydb?sslmode=disable&pool_max_conns=3&application_name=ten"
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, url)
	fmt.Println(conn == nil, port.ReplaceAllString(fmt.Sprint(err), ":PORT"))
	var ce *pgconn.ConnectError
	var oe *net.OpError
	fmt.Println(errors.As(err, &ce), errors.As(err, &oe) && oe.Op == "dial")
	cfg, err := pgxpool.ParseConfig(url)
	fmt.Println(cfg.ConnConfig.User, cfg.ConnConfig.Password, cfg.ConnConfig.Database, cfg.MaxConns, cfg.ConnConfig.RuntimeParams, err)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	fmt.Println(err)
	defer pool.Close()
	err = pool.QueryRow(ctx, "select name, weight from widgets where id=$1", 42).Scan(new(string), new(int64))
	fmt.Println(port.ReplaceAllString(fmt.Sprint(err), ":PORT"))
	fmt.Println(pool.Stat().TotalConns())
	_, err = pgx.ParseConfig("postgres://%zz")
	fmt.Println(err)
	m := pgtype.NewMap()
	for _, c := range []struct {
		oid uint32
		v   any
	}{{pgtype.Int4OID, int32(7)}, {pgtype.TextOID, "x"}, {pgtype.Int4ArrayOID, []int32{1, 2, 3}}, {pgtype.TextArrayOID, []string{"a", `b"c`, ""}}, {pgtype.BoolOID, true}, {pgtype.JSONBOID, map[string]int{"a": 1}}, {pgtype.DateOID, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)}, {pgtype.Float8OID, 1.5}, {pgtype.NumericOID, "12.340"}, {pgtype.Int4OID, "no"}} {
		text, terr := m.Encode(c.oid, pgtype.TextFormatCode, c.v, nil)
		bin, berr := m.Encode(c.oid, pgtype.BinaryFormatCode, c.v, nil)
		fmt.Printf("%d %q %v %x %v\n", c.oid, text, terr, bin, berr)
	}
	var ints []int32
	fmt.Println(m.Scan(pgtype.Int4ArrayOID, pgtype.TextFormatCode, []byte("{4,5,6}"), &ints), ints)
	var n pgtype.Numeric
	fmt.Println(m.Scan(pgtype.NumericOID, pgtype.TextFormatCode, []byte("12.340"), &n), n.Int, n.Exp)
	var ts pgtype.Timestamptz
	fmt.Println(m.Scan(pgtype.TimestamptzOID, pgtype.TextFormatCode, []byte("2026-12-24 10:00:00.5+01"), &ts), ts.Time.UTC())
	fmt.Println(pgx.Identifier{"my schema", `ta"ble`}.Sanitize())
	args := pgx.NamedArgs{"id": 1, "name": "x"}
	q, a, err := args.RewriteQuery(ctx, nil, "select * from t where id=@id and name=@name or id=@id", nil)
	fmt.Println(q, a, err)
	_ = pgx.RowToStructByName[Row]
	pe := &pgconn.PgError{Severity: "ERROR", Code: "42601", Message: "syntax error"}
	fmt.Println(pe, pe.SQLState())
}
