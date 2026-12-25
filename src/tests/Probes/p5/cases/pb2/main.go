package main

import (
	"context"
	"fmt"

	"github.com/cockroachdb/pebble/v2"
	"github.com/cockroachdb/pebble/v2/vfs"
)

func main() {
	db, err := pebble.Open("demo", &pebble.Options{FS: vfs.NewMem(), Logger: quiet{}})
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	b := db.NewBatch()
	for i := 0; i < 500; i++ {
		if err := b.Set([]byte(fmt.Sprintf("key%04d", i)), []byte(fmt.Sprintf("value %d", i*i)), nil); err != nil {
			fmt.Println("set:", err)
		}
	}
	fmt.Println("commit:", b.Commit(pebble.Sync), "count:", b.Count())
	v, closer, err := db.Get([]byte("key0042"))
	fmt.Println(string(v), err)
	if closer != nil {
		closer.Close()
	}
	fmt.Println("delete:", db.Delete([]byte("key0043"), pebble.Sync))
	_, _, err = db.Get([]byte("key0043"))
	fmt.Println(err)
	fmt.Println("flush:", db.Flush())
	it, err := db.NewIter(&pebble.IterOptions{LowerBound: []byte("key0040"), UpperBound: []byte("key0046")})
	if err != nil {
		fmt.Println(err)
		return
	}
	for ok := it.First(); ok; ok = it.Next() {
		fmt.Printf("%s=%s\n", it.Key(), it.Value())
	}
	fmt.Println(it.Close(), db.Compact(context.Background(), []byte("key"), []byte("kez"), false))
	fmt.Println("close:", db.Close())
}

type quiet struct{}

func (quiet) Infof(string, ...interface{})  {}
func (quiet) Errorf(string, ...interface{}) {}
func (quiet) Fatalf(f string, a ...interface{}) { panic(fmt.Sprintf(f, a...)) }
