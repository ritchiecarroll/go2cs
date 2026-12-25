package main

import "fmt"

type ch2 chan int
type rch <-chan int
type sem chan struct{}

func a(c chan int) (n int) {
outer:
	for v := range c {
		for w := range c {
			if w == 3 {
				continue outer
			}
			if w == 5 {
				break outer
			}
			n += w
		}
		n += v
	}
	return
}
func b(c <-chan int) (n int) {
	for range c {
		n++
	}
	return
}
func d(c ch2) (n int) {
	c <- 1
	v, ok := <-c
	n = <-c
	fmt.Println(v, ok)
	select {
	case c <- 1:
	case v = <-c:
	}
	for v := range c {
		n += v
	}
	return
}
func e(c rch) (n int) {
	var v int
	for v = range c {
		n += v
	}
	return n + v
}
func gen[C ~chan E, E any](c C) (n int) {
	for v := range c {
		_ = v
		n++
	}
	return
}
func main() {
	mk := func() chan int { c := make(chan int); go func() { c <- 1; c <- 2; close(c) }(); return c }
	s := make(sem, 1)
	s <- struct{}{}
	<-s
	fmt.Println(a(mk()), b(mk()), e(rch(mk())), gen(ch2(mk())))
	var fs []func() *int
	for v := range mk() {
		p := &v
		fs = append(fs, func() *int { return p })
	}
	for _, f := range fs {
		fmt.Println(*f())
	}
	m := map[string]chan int{"a": mk()}
	for m["b"] = range m2(m["a"]) {
	}
	func() {
		defer fmt.Println("d")
		for x := range mk() {
			defer fmt.Println(x)
		}
	}()
}
func m2(c chan int) chan chan int { r := make(chan chan int, 1); r <- c; close(r); return r }
