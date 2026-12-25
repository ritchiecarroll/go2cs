package main

import (
	"fmt"

	badger "github.com/dgraph-io/badger/v4"
)

func main() {
	db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	err = db.Update(func(txn *badger.Txn) error {
		for i := 0; i < 300; i++ {
			if err := txn.Set([]byte(fmt.Sprintf("key%04d", i)), []byte(fmt.Sprintf("value %d", i*i))); err != nil {
				return err
			}
		}
		return nil
	})
	fmt.Println("update:", err)
	err = db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("key0042"))
		if err != nil {
			return err
		}
		v, err := item.ValueCopy(nil)
		fmt.Println(string(v), err)
		_, err = txn.Get([]byte("missing"))
		fmt.Println(err)
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		n := 0
		for it.Seek([]byte("key0290")); it.Valid(); it.Next() {
			n++
		}
		fmt.Println("from key0290:", n)
		return nil
	})
	fmt.Println("view:", err)
	fmt.Println("close:", db.Close())
}
