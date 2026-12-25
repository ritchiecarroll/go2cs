package main

import (
	"fmt"
	"sync"
	"time"
)

type totals struct {
	mu sync.Mutex
	n  int
}

func (t *totals) add() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.n++
}

func main() {
	var wg sync.WaitGroup
	t := &totals{}
	t.mu.Lock()
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); t.add() }()
	}
	time.Sleep(200 * time.Millisecond)
	t.mu.Unlock()
	wg.Wait()
	fmt.Println(t.n)
}
