package main

import (
	"fmt"
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

func main() {
	dir, _ := os.MkdirTemp("", "bolt")
	defer os.RemoveAll(dir)
	name := filepath.Join(dir, "a.db")
	for i := 0; i < 2; i++ {
		db, err := bolt.Open(name, 0600, nil)
		if err != nil {
			fmt.Println(err)
			return
		}
		err = db.Update(func(tx *bolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists([]byte("users"))
			if err != nil {
				return err
			}
			for k := 0; k < 500; k++ {
				if err := b.Put([]byte(fmt.Sprintf("key%d-%04d", i, k)), []byte(fmt.Sprint(k*k))); err != nil {
					return err
				}
			}
			return nil
		})
		fmt.Println(err)
		db.View(func(tx *bolt.Tx) error {
			b := tx.Bucket([]byte("users"))
			fmt.Println(string(b.Get([]byte("key0-0499"))), b.Stats().KeyN)
			return nil
		})
		fmt.Println(db.Close())
	}
}
