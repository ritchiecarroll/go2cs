// DeferCloseDefinedChan defers and spawns close, delete and clear on values of defined channel, map and slice types. The
// argument is read when the defer or go statement runs: a later assignment to the variable changes nothing.
package main

import (
	"fmt"
	"sync"
)

type CI chan int
type CS chan<- string
type CSt chan struct{}
type M map[string]int
type L []int
type H struct {
	c    CI
	done CSt
	m    M
}

func (h *H) run() {
	defer close(h.done)
	defer close(h.c)
	h.c <- 1
}

func gen(n int) CI {
	c := make(CI, n)
	defer close(c)
	for i := range n {
		c <- i
	}
	return c
}

func send(c CS) { defer close(c); c <- "a" }

func swap() (r []bool) {
	a, b := make(CI, 1), make(CI, 1)
	c := a
	func() { defer close(c); c = b }()
	_, ok := <-a
	r = append(r, ok)
	select {
	case <-b:
		r = append(r, true)
	default:
		r = append(r, false)
	}
	return
}

func main() {
	for v := range gen(3) {
		fmt.Println(v)
	}
	h := &H{make(CI, 1), make(CSt), M{"a": 1, "b": 2}}
	go h.run()
	<-h.done
	fmt.Println(<-h.c)
	s := make(chan string, 1)
	send(s)
	x, ok := <-s
	y, ok2 := <-s
	fmt.Println(x, ok, y, ok2, swap())
	d := make(CSt)
	go close(d)
	<-d
	func() { defer delete(h.m, "a"); defer fmt.Println(len(h.m)) }()
	fmt.Println(h.m)
	l := L{1, 2, 3}
	func() { defer clear(l[1:]) }()
	fmt.Println(l)
	func() { defer clear(h.m) }()
	fmt.Println(len(h.m))
	func() { defer func() { fmt.Println(recover()) }(); defer close(CI(nil)) }()
	func() { defer func() { fmt.Println(recover()) }(); defer close(d) }()
	var wg sync.WaitGroup
	wg.Add(1)
	t := []CI{make(CI)}
	go func() { defer wg.Done(); defer close(t[0]) }()
	wg.Wait()
	_, ok = <-t[0]
	fmt.Println(ok)
}
