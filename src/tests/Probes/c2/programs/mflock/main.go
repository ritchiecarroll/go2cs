package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
)

func main() {
	d, _ := os.MkdirTemp("", "fl")
	defer os.RemoveAll(d)
	f := flock.New(filepath.Join(d, "x.lock"))
	ok, err := f.TryLock()
	fmt.Println(ok, err, f.Locked())
	g := flock.New(filepath.Join(d, "x.lock"))
	ok, err = g.TryLock()
	fmt.Println(ok, err, f.Unlock())
	ok, err = g.TryRLock()
	fmt.Println(ok, err, g.RLocked(), g.Unlock())
}
