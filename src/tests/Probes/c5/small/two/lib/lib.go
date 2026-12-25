// Package lib runs a pool of workers.
package lib

import "sync"

type Pool struct {
	in  chan int
	out chan int
	wg  sync.WaitGroup
}

func New(n int) *Pool {
	p := &Pool{in: make(chan int), out: make(chan int)}
	for i := 0; i < n; i++ {
		p.wg.Add(1)
		go p.work()
	}
	return p
}

func (p *Pool) work() {
	defer p.wg.Done()
	for {
		v, ok := <-p.in
		if !ok {
			return
		}
		p.out <- v * 2
	}
}

func (p *Pool) Send(v int) { p.in <- v }
func (p *Pool) Get() int   { return <-p.out }
func (p *Pool) Close()     { close(p.in); p.wg.Wait() }

func Wait[T any](c chan T) T { return <-c }
