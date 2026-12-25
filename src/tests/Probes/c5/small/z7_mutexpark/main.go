package main

import (
	"fmt"
	"sync"
	"time"
)

type tot struct { mu sync.Mutex; n int }
func (t *tot) add() { t.mu.Lock(); t.n++; t.mu.Unlock() }

func main() {
	var wg sync.WaitGroup
	t := &tot{}; t.mu.Lock()
	for range 400 {
		wg.Add(1)
		go func() { t.add(); wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	t.mu.Unlock()
	wg.Wait()
	fmt.Println("done")
}
