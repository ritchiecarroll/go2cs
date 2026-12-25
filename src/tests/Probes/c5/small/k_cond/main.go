package main

import (
	"time"
	"fmt"
	"sync"
)
func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	c := sync.NewCond(&mu)
	ready, n := false, 0
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			for !ready {
				c.Wait()
			}
			n++
			mu.Unlock()
		}()
	}
	mu.Lock()
	time.Sleep(100 * time.Millisecond)
	ready = true
	mu.Unlock()
	c.Broadcast()
	wg.Wait()
	fmt.Println(n)
}
