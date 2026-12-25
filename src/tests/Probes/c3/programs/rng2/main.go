package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

type Jobs chan int
type item struct {
	n   int
	arr [4]int
}
type pool struct {
	jobs chan item
	done Jobs
	wg   sync.WaitGroup
}

func (p *pool) worker(id int) {
	defer p.wg.Done()
	for it := range p.jobs {
		p.done <- it.n + it.arr[1]
	}
}
func drain[T any](c <-chan T) (n int) {
	for range c {
		n++
	}
	return
}
func empty[T any]() (n int) {
	c := make(chan T)
	go func() { time.Sleep(time.Millisecond); close(c) }()
	for v := range c {
		_ = v
		n++
	}
	return
}
func arrays() (n int) {
	c := make(chan [3]int)
	go func() {
		for i := range 5 {
			c <- [3]int{i, i, i}
		}
		close(c)
	}()
	for a := range c {
		n += a[0] + a[2]
	}
	e := make(chan [3]int)
	go func() { time.Sleep(time.Millisecond); close(e) }()
	for a := range e {
		n += a[0]
	}
	return
}
func gen(n int) <-chan int {
	c := make(chan int)
	go func() {
		defer close(c)
		for i := 2; i < n; i++ {
			c <- i
		}
	}()
	return c
}
func filter(in <-chan int, p int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			if v%p != 0 {
				out <- v
			}
		}
	}()
	return out
}
func panics() (r any) {
	defer func() { r = recover() }()
	for v := range gen(9) {
		if v == 5 {
			panic(v)
		}
	}
	return nil
}
func deferred() (n int) {
	func() {
		for v := range gen(6) {
			defer func() { n = n*10 + v }()
		}
	}()
	return
}
func labels() (s string) {
outer:
	for v := range gen(100) {
		switch {
		case v%2 == 0:
			continue outer
		case v > 20:
			break outer
		}
		for w := range gen(v) {
			if w > 3 {
				continue outer
			}
			s += fmt.Sprint(v, w, " ")
		}
	}
	return
}
func captured() (n int) {
	var fs []func() int
	for v := range gen(6) {
		fs = append(fs, func() int { v *= 2; return v })
	}
	for _, f := range fs {
		n = n*100 + f() + f()
	}
	return
}
func chans() (n int) {
	cc := make(chan (<-chan int))
	go func() {
		for i := range 4 {
			cc <- gen(i + 3)
		}
		close(cc)
	}()
	for c := range cc {
		for v := range c {
			n += v
		}
	}
	return
}
func iter(yield func(int) bool) {
	for v := range gen(8) {
		if !yield(v) {
			return
		}
	}
}
func nilchan() bool {
	var c chan int
	hit := make(chan bool)
	go func() {
		for range c {
		}
		hit <- true
	}()
	select {
	case <-hit:
		return true
	case <-time.After(20 * time.Millisecond):
		return false
	}
}
func trace() string {
	c := make(chan int)
	go func() {
		for range c {
		}
	}()
	time.Sleep(20 * time.Millisecond)
	b := make([]byte, 1<<16)
	s := string(b[:runtime.Stack(b, true)])
	close(c)
	for i := 0; i+12 < len(s); i++ {
		if s[i:i+12] == "chan receive" {
			return s[i : i+12]
		}
	}
	return "?"
}
type sem chan struct{}

func (s sem) with(f func()) {
	s <- struct{}{}
	defer func() { <-s }()
	f()
}

type mbox struct{ in, out Jobs }

var order string

func ord(b *mbox, s string) *mbox { order += s; return b }
func recvOne(c Jobs) int           { v := <-c; order += "r"; return v }
func defined() (r []any) {
	s := make(sem, 3)
	var mu sync.Mutex
	var wg sync.WaitGroup
	cur, most, total := 0, 0, 0
	for i := range 60 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.with(func() {
				mu.Lock()
				cur++
				most = max(most, cur)
				total += i
				mu.Unlock()
				time.Sleep(200 * time.Microsecond)
				mu.Lock()
				cur--
				mu.Unlock()
			})
		}()
	}
	wg.Wait()
	b := &mbox{in: make(Jobs), out: make(Jobs, 1)}
	go func() {
		for i := range 5 {
			b.in <- i
		}
		close(b.in)
	}()
	ord(b, "a").out <- recvOne(ord(b, "b").in)
	got := <-b.out
	n := 0
	for v := range b.in {
		n = n*10 + v
	}
	func() {
		defer func() { r = append(r, recover()) }()
		b.in <- 1
	}()
	return append(r, most <= 3, total, got, n, order)
}
func main() {
	fmt.Println(defined()...)
	p := &pool{jobs: make(chan item), done: make(Jobs, 3)}
	for i := range 400 {
		p.wg.Add(1)
		go p.worker(i)
	}
	go func() {
		for i := range 3000 {
			p.jobs <- item{n: i, arr: [4]int{0, 1}}
		}
		close(p.jobs)
		p.wg.Wait()
		close(p.done)
	}()
	t, k := 0, 0
	for v := range p.done {
		t += v
		k++
	}
	fmt.Println(t, k)
	fmt.Println(drain(gen(50)), empty[int](), empty[string](), empty[[3]int](), arrays())
	c := gen(200)
	for range 20 {
		q := <-c
		fmt.Print(q, " ")
		c = filter(c, q)
	}
	fmt.Println()
	fmt.Println(panics(), deferred(), labels(), captured(), chans())
	for v := range iter {
		if v == 6 {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println(nilchan(), trace())
	var last int
	for last = range gen(12) {
	}
	m := map[string]int{}
	for m["x"] = range gen(7) {
	}
	fmt.Println(last, m)
}
