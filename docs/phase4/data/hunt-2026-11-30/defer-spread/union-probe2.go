package main

import (
	"fmt"
	"strings"
)

var tr []string

func note(s string) { tr = append(tr, s) }

func flush(label string) {
	fmt.Printf("%s: %s\n", label, strings.Join(tr, ","))
	tr = nil
}

type N int

func (n N) Get() int { return int(n) }

type C struct{ n int }

func (c C) Get() int { return c.n }

type W struct{ *C }

func g() (int, int) { note("g"); return 1, 2 }

func f(a, b int) int { note("f"); return a + b }

func mk() C { note("mk"); return C{5} }

func use3(fn func() int, v int) { note(fmt.Sprint("use3 ", fn(), v)) }

func use4(v int, fn func() int) { note(fmt.Sprint("use4 ", v, fn())) }

func twice(fn func() int) int { return fn() + fn() }

func useb(b bool) { note(fmt.Sprint("useb ", b)) }

func ok() bool { note("ok"); return true }

func deferred() {
	c := C{1}
	n := N(1)
	w := W{&C{1}}
	s := []C{{1}}
	defer use3(c.Get, f(g()))
	defer use3(n.Get, f(g()))
	defer use3(w.Get, f(g()))
	defer use3(s[0].Get, f(g()))
	defer use4(f(g()), mk().Get)
	defer useb(ok() && twice(c.Get) > f(g()))
	defer useb(f(g()) > 0 && twice(s[0].Get) > 0)
	c.n = 9
	n = 9
	w.n = 9
	s[0].n = 9
	note("body")
}

func spawned() {
	c := C{1}
	done := make(chan bool)
	go func(fn func() int, v int) { note(fmt.Sprint("go ", fn(), v)); close(done) }(c.Get, f(g()))
	c.n = 9
	<-done
}

func main() {
	deferred()
	flush("deferred")
	spawned()
	flush("spawned")
}
