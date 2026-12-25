package main

import (
	"fmt"
	"unsafe"
)

type T struct{ X int }

type Labels map[string]int

//go:noinline
func store(p unsafe.Pointer, v unsafe.Pointer) { *(*unsafe.Pointer)(p) = v }

//go:noinline
func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }

func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	run("map nil", func() string {
		m := map[string]int{"a": 1}
		store(unsafe.Pointer(&m), nil)
		return fmt.Sprint(m == nil, len(m))
	})
	run("named map nil", func() string {
		m := Labels{"a": 1}
		store(unsafe.Pointer(&m), nil)
		return fmt.Sprint(m == nil, len(m))
	})
	run("map nonnil", func() string {
		m := map[string]int{"a": 1}
		n := map[string]int{"b": 2}
		store(unsafe.Pointer(&m), load(unsafe.Pointer(&n)))
		n["c"] = 3
		return fmt.Sprint(len(m), m["b"], m["c"])
	})
	run("chan nil", func() string {
		c := make(chan int, 1)
		store(unsafe.Pointer(&c), nil)
		return fmt.Sprint(c == nil)
	})
	run("chan nonnil", func() string {
		c := make(chan int, 1)
		d := make(chan int, 1)
		store(unsafe.Pointer(&c), load(unsafe.Pointer(&d)))
		d <- 5
		return fmt.Sprint(c == d, <-c)
	})
	run("func nil", func() string {
		f := func() int { return 1 }
		store(unsafe.Pointer(&f), nil)
		return fmt.Sprint(f == nil)
	})
	run("func nonnil", func() string {
		f := func() int { return 1 }
		g := func() int { return 2 }
		store(unsafe.Pointer(&f), load(unsafe.Pointer(&g)))
		return fmt.Sprint(f())
	})
	run("ptr nil", func() string {
		q := &T{X: 1}
		store(unsafe.Pointer(&q), nil)
		return fmt.Sprint(q == nil)
	})
	run("ptr nonnil", func() string {
		q := &T{X: 1}
		r := &T{X: 7}
		store(unsafe.Pointer(&q), unsafe.Pointer(r))
		return fmt.Sprint(q.X, q == r)
	})
	run("field map nil", func() string {
		s := struct{ M map[string]int }{M: map[string]int{"x": 1}}
		store(unsafe.Pointer(&s.M), nil)
		return fmt.Sprint(s.M == nil)
	})
	run("slice data nil", func() string {
		sl := []int{1, 2, 3}
		store(unsafe.Pointer(&sl), nil)
		return fmt.Sprint(sl == nil, len(sl), cap(sl))
	})
}
