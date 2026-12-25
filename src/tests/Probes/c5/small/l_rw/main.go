package main

import (
	"fmt"
	"sync"
	"time"
)
func main() {
	var wg sync.WaitGroup
	var mu sync.RWMutex
	n := 400
	mu.Lock()
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.RLock()
			_ = n
			mu.RUnlock()
		}()
	}
	time.Sleep(200 * time.Millisecond)
	mu.Unlock()
	wg.Wait()
	fmt.Println(n)
}
