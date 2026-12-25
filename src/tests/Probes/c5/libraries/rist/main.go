package main

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/tidwall/buntdb"
)

func main() {
	c, err := ristretto.NewCache(&ristretto.Config[string, string]{NumCounters: 1e4, MaxCost: 1 << 20, BufferItems: 64})
	fmt.Println(err, c.Set("k", "v", 1))
	c.Wait()
	v, ok := c.Get("k")
	fmt.Println(v, ok)
	c.Del("k")
	c.Wait()
	_, ok = c.Get("k")
	fmt.Println(ok)
	c.Close()
	bt, _ := buntdb.Open(":memory:")
	bt.CreateIndex("age", "user:*", buntdb.IndexJSON("age"))
	fmt.Println(bt.Update(func(tx *buntdb.Tx) error {
		tx.Set("user:1", `{"n":"T","age":38}`, nil)
		tx.Set("user:2", `{"n":"J","age":9}`, nil)
		tx.Set("fleet:0:pos", "[-115.567 33.532]", nil)
		tx.Set("tmp", "x", &buntdb.SetOptions{Expires: true, TTL: time.Millisecond})
		prev, rep, err := tx.Set("user:2", `{"n":"J","age":47}`, nil)
		fmt.Println(prev, rep, err)
		return nil
	}))
	time.Sleep(20 * time.Millisecond)
	bt.View(func(tx *buntdb.Tx) error {
		tx.Ascend("age", func(k, v string) bool { fmt.Print(k, v, " "); return true })
		_, err := tx.Get("tmp")
		fmt.Println(err)
		return nil
	})
	fmt.Println(bt.Update(func(tx *buntdb.Tx) error { tx.Set("roll", "1", nil); return errors.New("back") }), bt.View(func(tx *buntdb.Tx) error { _, err := tx.Get("roll"); return err }))
	keys := []string{}
	bt.View(func(tx *buntdb.Tx) error {
		return tx.AscendKeys("*", func(k, v string) bool { keys = append(keys, k); return true })
	})
	sort.Strings(keys)
	fmt.Println(keys, bt.Close())
}
