package main

import "fmt"

type NF func() int

func (f NF) Peek() int       { return f() }
func (f NF) Plus(k int) int  { return f() + k }
func (f NF) send(c chan int) { c <- f() }

type H struct{ f NF }

func one() int { return 1 }
func two() int { return 2 }

// a: a parameter that a closure also captures and writes (it escapes)
func a(v NF) {
	peek := v.Peek
	set := func() { v = two }
	set()
	fmt.Println("a", peek(), v())
}

// b: a field of a parameter, and a parameter of a struct holding the func
func b(h H) {
	peek := h.f.Peek
	h.f = two
	fmt.Println("b", peek(), h.f())
}

// c: a method value with an argument, bound in a loop over a parameter that changes each pass
func c(v NF) {
	var fs []func(int) int
	for i := 0; i < 2; i++ {
		fs = append(fs, v.Plus)
		k := i
		v = func() int { return 10 * (k + 1) }
	}
	fmt.Println("c", fs[0](1), fs[1](1), v())
}

// d: go and defer on a func-typed parameter and result
func d(v NF) (r NF) {
	r = one
	ch := make(chan int, 2)
	go v.send(ch)
	x := <-ch
	defer func() { fmt.Println("d", x, <-ch) }()
	defer r.send(ch)
	v, r = two, two
	return
}

// e: the method value taken inside a closure, called after the outer write
func e(v NF) {
	get := func() func() int { return v.Peek }
	p1 := get()
	v = two
	p2 := get()
	fmt.Println("e", p1(), p2())
}

// f: a local (the control) and a variadic/func parameter passed straight to a call
func use(g func() int) int { return g() }

func f(v NF) {
	loc := NF(one)
	lp := loc.Peek
	loc = two
	fmt.Println("f", lp(), use(v.Peek), loc())
}

func main() {
	a(one)
	b(H{one})
	c(one)
	d(one)
	e(one)
	f(one)
}
