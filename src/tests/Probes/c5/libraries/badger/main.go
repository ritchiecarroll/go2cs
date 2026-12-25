package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/dgraph-io/ristretto/v2"
	"github.com/tidwall/buntdb"
)

func main() {
	dir, _ := os.MkdirTemp("", "badger")
	defer os.RemoveAll(dir)
	opts := badger.DefaultOptions(dir).WithLogger(nil).WithValueLogFileSize(1 << 20).WithMemTableSize(1 << 20).WithValueThreshold(64)
	db, err := badger.Open(opts)
	if err != nil {
		panic(err)
	}
	fmt.Println(db.Update(func(txn *badger.Txn) error {
		if err := txn.Set([]byte("answer"), []byte("42")); err != nil {
			return err
		}
		return txn.SetEntry(badger.NewEntry([]byte("meta"), []byte("m")).WithMeta(7))
	}))
	wb := db.NewWriteBatch()
	for i := range 5000 {
		if err := wb.Set(fmt.Appendf(nil, "key%05d", i), []byte(fmt.Sprintf("%0*d", 10+i%200, i))); err != nil {
			panic(err)
		}
	}
	fmt.Println(wb.Flush())
	db.View(func(txn *badger.Txn) error {
		it, err := txn.Get([]byte("answer"))
		v, _ := it.ValueCopy(nil)
		fmt.Println(string(v), err, it.Version() > 0)
		m, _ := txn.Get([]byte("meta"))
		_, err = txn.Get([]byte("none"))
		fmt.Println(m.UserMeta(), errors.Is(err, badger.ErrKeyNotFound), err)
		o := badger.DefaultIteratorOptions
		o.Reverse = true
		o.Prefix = []byte("key")
		iter := txn.NewIterator(o)
		defer iter.Close()
		n, size := 0, 0
		for iter.Seek([]byte("key03000")); iter.Valid(); iter.Next() {
			iter.Item().Value(func(v []byte) error { size += len(v); return nil })
			if n++; n < 3 {
				fmt.Printf("%s ", iter.Item().Key())
			}
		}
		fmt.Println(n, size)
		return nil
	})
	fmt.Println(db.View(func(txn *badger.Txn) error { return txn.Set([]byte("x"), nil) }))
	t1, t2 := db.NewTransaction(true), db.NewTransaction(true)
	t1.Get([]byte("answer"))
	t2.Get([]byte("answer"))
	t1.Set([]byte("answer"), []byte("1"))
	t2.Set([]byte("answer"), []byte("2"))
	fmt.Println(t1.Commit(), t2.Commit())
	fmt.Println(db.Update(func(txn *badger.Txn) error { return txn.Delete([]byte("meta")) }), db.RunValueLogGC(0.9))
	seq, _ := db.GetSequence([]byte("seq"), 10)
	a, _ := seq.Next()
	b, _ := seq.Next()
	fmt.Println(a, b, seq.Release(), db.Close())
	db, err = badger.Open(opts)
	fmt.Println(err)
	n := 0
	db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Rewind(); it.Valid(); it.Next() {
			n++
		}
		i, _ := txn.Get([]byte("answer"))
		return i.Value(func(v []byte) error { fmt.Println(string(v)); return nil })
	})
	fmt.Println(n, db.Close())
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
	bt.CreateSpatialIndex("fleet", "fleet:*:pos", buntdb.IndexRect)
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
		tx.Intersects("fleet", "[-117 30],[-112 36]", func(k, v string) bool { fmt.Println(k, v); return true })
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
