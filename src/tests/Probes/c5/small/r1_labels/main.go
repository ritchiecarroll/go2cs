package main

import (
	"fmt"
	"sync"
)

type q chan int

func (c q) sum() (n int) {
	for v := range c {
		n += v
	}
	return
}

type pool struct {
	in  <-chan int
	out chan<- int
}

func (p *pool) run() error {
	defer func() { p.out <- -1 }()
	for v := range p.in {
		switch {
		case v%7 == 0:
			continue
		case v < 0:
			return fmt.Errorf("neg %d", v)
		}
		p.out <- v
	}
	return nil
}

func first(c chan [2]int) (r [2]int) {
	for r = range c {
		if r[0] == 3 {
			break
		}
	}
	return
}

func main() {
	in, out := make(chan int), make(chan int)
	const w = 50
	for range w {
		p := &pool{in, out}
		go p.run()
	}
	go func() {
		for i := range 700 {
			in <- i
		}
		close(in)
	}()
	done, s := 0, 0
	for v := range out {
		if v == -1 {
			if done++; done == w {
				break
			}
			continue
		}
		s += v
	}
	fmt.Println(s)
	c := make(q)
	var wg sync.WaitGroup
	res := make([]int, 5)
	for i := range res {
		wg.Go(func() { res[i] = c.sum() })
	}
	for i := range 100 {
		c <- i
	}
	close(c)
	wg.Wait()
	t := 0
	for _, r := range res {
		t += r
	}
	fmt.Println(t)
	a := make(chan [2]int)
	go func() {
		for i := range 5 {
			select {
			case a <- [2]int{i, i * i}:
			case <-make(chan int):
			}
		}
	}()
	fmt.Println(first(a))
	fs := []func() int{}
	b := make(chan int, 4)
	for i := range 4 {
		b <- i
	}
	close(b)
outer:
	for v := range b {
		fs = append(fs, func() int { v *= 10; return v })
		for {
			if v == 2 {
				break outer
			}
			continue outer
		}
	}
	for _, f := range fs {
		fmt.Println(f(), f())
	}
	n := 0
	for range b {
		n++
	}
	fmt.Println(n)
}
