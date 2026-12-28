// The sample program for github.com/go-sql-driver/mysql v1.10.0, without a server: a DSN read, changed and written, and two refused.
package main

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

func main() {
	c, err := mysql.ParseDSN("bob:s@cret@tcp(db.example.com)/app?parseTime=true&timeout=5s&charset=utf8mb4")
	fmt.Println(c.User, c.Passwd, c.Net, c.Addr, c.DBName, c.ParseTime, c.Timeout, err)
	c.Loc = time.UTC
	c.InterpolateParams = true
	fmt.Println(c.FormatDSN())
	for _, dsn := range []string{"bob@/app?timeout=soon", "bob@tcp(db.example.com"} {
		_, err = mysql.ParseDSN(dsn)
		fmt.Println(err)
	}
	fmt.Println((&mysql.MySQLError{Number: 1062, SQLState: [5]byte{'2', '3', '0', '0', '0'}, Message: "Duplicate entry"}).Error())
	fmt.Println(sql.Drivers())
}
