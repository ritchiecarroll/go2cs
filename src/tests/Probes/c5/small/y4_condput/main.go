package main

import (
	"fmt"
	"sync"
	"time"
)

type pool struct {
	mu sync.Mutex
	c  *sync.Cond
	ok bool
}

func (p *pool) wait() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for !p.ok {
		p.c.Wait()
	}
}

func main() {
	p := &pool{}
	p.c = sync.NewCond(&p.mu)
	var wg sync.WaitGroup
	for range 400 {
		wg.Go(func() { p.wait() })
	}
	time.Sleep(200 * time.Millisecond)
	p.mu.Lock()
	p.ok = true
	p.mu.Unlock()
	p.c.Broadcast()
	wg.Wait()
	fmt.Println("done")
}
