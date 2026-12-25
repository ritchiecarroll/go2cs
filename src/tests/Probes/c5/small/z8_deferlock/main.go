package main

import (
	"fmt"
	"sync"
	"time"
)

type tot struct { mu sync.Mutex; n int }

func main() {
	var wg sync.WaitGroup
	t := &tot{}; t.mu.Lock()
	for range 400 {
		wg.Add(1)
		go func() { defer wg.Done(); t.mu.Lock(); defer t.mu.Unlock(); t.n++ }()
	}
	time.Sleep(200 * time.Millisecond)
	t.mu.Unlock()
	wg.Wait()
	fmt.Println("done")
}
