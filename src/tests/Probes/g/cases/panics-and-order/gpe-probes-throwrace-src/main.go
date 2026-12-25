package main

import (
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		wg.Done()
		var mu sync.Mutex
		mu.Unlock()
	}()

	wg.Wait()
	time.Sleep(10 * time.Millisecond)
	panic("panic in main")
}
