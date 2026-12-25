package main

import (
	"bytes"
	"fmt"
	"github.com/pierrec/lz4/v4"
	"io"
	"strings"

	"github.com/hashicorp/go-memdb"
)

type person struct {
	ID   string
	Name string
	Age  int
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.SplitN(fmt.Sprint(r), "\n", 2)[0])
		}
	}()
	f()
}

func main() {
	try("memdb", func() {
		db, err := memdb.NewMemDB(&memdb.DBSchema{Tables: map[string]*memdb.TableSchema{"p": {Name: "p", Indexes: map[string]*memdb.IndexSchema{
			"id":  {Name: "id", Unique: true, Indexer: &memdb.StringFieldIndex{Field: "ID"}},
			"age": {Name: "age", Indexer: &memdb.IntFieldIndex{Field: "Age"}}}}}})
		fmt.Println(err)
		tx := db.Txn(true)
		for i, n := range []string{"x", "y", "z"} {
			fmt.Println(tx.Insert("p", &person{n, n + n, 30 - i}))
		}
		tx.Commit()
		it, err := db.Txn(false).LowerBound("p", "age", 29)
		fmt.Println(err)
		for o := it.Next(); o != nil; o = it.Next() {
			fmt.Println(*o.(*person))
		}
	})
	try("lz4", func() {
		var b bytes.Buffer
		w := lz4.NewWriter(&b)
		n, err := w.Write(bytes.Repeat([]byte("hello lz4 "), 1000))
		fmt.Println(n, err, w.Close(), b.Len())
		o, err := io.ReadAll(lz4.NewReader(&b))
		fmt.Println(len(o), err, string(o[:20]))
	})
}
