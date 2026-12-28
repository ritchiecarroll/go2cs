// The sample program for github.com/lib/pq v1.12.3, without a server: quoting, arrays both ways, and a DSN that is refused.
package main

import (
	"database/sql"
	"fmt"

	"github.com/lib/pq"
)

func main() {
	fmt.Println(pq.QuoteIdentifier(`a"b`), pq.QuoteLiteral(`it's \ here`))
	v, err := pq.Array([]string{"a", `b "c"`, ""}).Value()
	fmt.Println(v, err)
	var n []int64
	fmt.Println(pq.Array(&n).Scan([]byte("{1,-2,3}")), n)
	url, err := pq.ParseURL("postgres://bob:secret@db.example.com/app?sslmode=verify-full")
	fmt.Println(url, err)
	fmt.Println(pq.CopyIn("rows", "id", "Name"))
	_, err = pq.NewConnector("dbname=app sslmode=sometimes")
	fmt.Println(err)
	fmt.Println(sql.Drivers())
}
