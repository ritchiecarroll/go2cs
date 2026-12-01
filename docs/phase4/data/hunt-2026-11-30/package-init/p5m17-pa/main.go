package main

import (
	"fmt"
	"sync"
	"time"

	"go2cs/probe/lib"
)

var base = 3

// a: sync.WaitGroup.Go (Go 1.25), the goroutine reads a package variable
var total = sum()

func sum() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	t := 0
	for i := 0; i < 3; i++ {
		wg.Go(func() {
			mu.Lock()
			t += base
			mu.Unlock()
		})
	}
	wg.Wait()
	return t
}

// b: another package of the module starts the goroutine and calls back
var doubled = lib.Run(func() int { return base * 2 })

// c: the go statement is in a method the initializer's function calls
type server struct{ c chan int }

func (s *server) start() { go func() { s.c <- base + 1 }() }

var srv = newServer()

func newServer() int {
	s := &server{c: make(chan int)}
	s.start()
	return <-s.c
}

// d: a function literal called at once
var lit = func() int {
	c := make(chan int)
	go func() { c <- base + 2 }()
	return <-c
}()

// e: a second variable reading the first, and a two-value form
var next = srv + 1

var lo, hi = pair()

func pair() (int, int) {
	c := make(chan int)
	go func() { c <- base }()
	v := <-c
	return v, v * 10
}

// f: time.AfterFunc starts it
var timed = after()

func after() int {
	c := make(chan int, 1)
	time.AfterFunc(0, func() { c <- base + 3 })
	return <-c
}

// g: a generic function
var gen = startG[int](4)

func startG[T any](v T) T {
	c := make(chan T)
	go func() { _ = base; c <- v }()
	return <-c
}

// h: a goroutine that the initializer does not wait for
var loose = fire()

var fired = make(chan int, 1)

func fire() bool {
	go func() { fired <- base }()
	return true
}

func main() {
	fmt.Println(total, doubled, srv, lit, next, lo, hi, timed, gen, loose, <-fired)
}
