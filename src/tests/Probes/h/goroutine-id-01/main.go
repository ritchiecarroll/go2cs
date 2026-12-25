package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/petermattis/goid"
	"github.com/sasha-s/go-deadlock"
)

func main() {
	if len(os.Args) > 1 {
		var mu deadlock.Mutex
		mu.Lock()
		fmt.Println("locked")
		mu.Unlock()
		return
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	seen, agree := map[int64]bool{}, 0
	main := goid.Get()
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := goid.Get()
			var b [64]byte
			stack := goid.ExtractGID(b[:runtime.Stack(b[:], false)])
			runtime.Gosched()
			mu.Lock()
			defer mu.Unlock()
			seen[id] = true
			if id == stack && id == goid.Get() && id != main {
				agree++
			}
		}()
	}
	wg.Wait()
	fmt.Println(main == goid.Get(), main, len(seen), agree)
}
