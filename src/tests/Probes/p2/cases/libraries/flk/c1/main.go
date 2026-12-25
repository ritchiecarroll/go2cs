package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
)

func main() {
	dir, err := os.MkdirTemp("", "flk")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "x.lock")
	a, b := flock.New(path), flock.New(path)
	ok, err := a.TryLock()
	fmt.Println(ok, err, a.Locked(), a.RLocked())
	ok, err = b.TryLock()
	fmt.Println(ok, err, b.Locked())
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	ok, err = b.TryLockContext(ctx, 5*time.Millisecond)
	fmt.Println(ok, err)
	fmt.Println(a.Unlock(), a.Locked())
	fmt.Println(a.RLock(), a.RLocked())
	ok, err = b.TryRLock()
	fmt.Println(ok, err, b.RLocked())
	fmt.Println(b.TryLock())
	fmt.Println(a.Close(), b.Close())
	fmt.Println(b.Lock(), b.Locked(), filepath.Base(b.Path()))
	fmt.Println(b.Close())
}
