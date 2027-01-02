package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

func main() {
	dir, err := os.MkdirTemp("", "watch")
	fmt.Println(err)
	defer os.RemoveAll(dir)
	w, err := fsnotify.NewWatcher()
	fmt.Println(err, w.Add(dir), len(w.WatchList()))
	path := filepath.Join(dir, "a.txt")
	wait := func(op fsnotify.Op) {
		for {
			select {
			case e := <-w.Events:
				if e.Has(op) {
					fmt.Println(filepath.Base(e.Name), op)
					return
				}
			case err := <-w.Errors:
				fmt.Println(err)
			case <-time.After(20 * time.Second):
				fmt.Println("no", op)
				return
			}
		}
	}
	f, _ := os.Create(path)
	wait(fsnotify.Create)
	f.WriteString("hello")
	f.Sync()
	wait(fsnotify.Write)
	f.Close()
	os.Remove(path)
	wait(fsnotify.Remove)
	fmt.Println(w.Remove(dir), len(w.WatchList()))
	fmt.Println(errors.Is(w.Remove(dir), fsnotify.ErrNonExistentWatch))
	fmt.Println(w.Close(), errors.Is(w.Add(dir), fsnotify.ErrClosed), fsnotify.Create|fsnotify.Write)
}
