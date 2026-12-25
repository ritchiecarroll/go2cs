package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/petermattis/goid"
	"github.com/sasha-s/go-deadlock"
)

func main() {
	if len(os.Args) > 2 {
		fmt.Println(goid.Get())
	}
	deadlock.Opts.Disable = true
	var mu deadlock.Mutex
	var rw deadlock.RWMutex
	var wg sync.WaitGroup
	n := 0
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rw.RLock()
			rw.RUnlock()
			mu.Lock()
			n++
			mu.Unlock()
		}()
	}
	wg.Wait()
	rw.Lock()
	rw.Unlock()
	fmt.Println(n, mu.TryLock())
}
