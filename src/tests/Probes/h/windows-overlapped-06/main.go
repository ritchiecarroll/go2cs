package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

func main() {
	dir, err := os.MkdirTemp("", "fsnprobe")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	w, err := fsnotify.NewWatcher()
	if err != nil {
		panic(err)
	}
	defer w.Close()

	if err := w.Add(dir); err != nil {
		panic(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		panic(err)
	}

	select {
	case ev := <-w.Events:
		fmt.Println("event", filepath.Base(ev.Name), ev.Op.Has(fsnotify.Create))
	case err := <-w.Errors:
		fmt.Println("error", err)
	case <-time.After(5 * time.Second):
		fmt.Println("timeout")
	}
}
