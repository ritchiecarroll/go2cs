// A bidirectional channel that a multi-value expression stores into a directional slot takes the slot's direction, as
// one stored on its own does. Generic code reads the direction from the value: reflect.TypeOf(v) and a type switch
// over a T say what the channel can do. This file holds the statements; slots.go holds the places a result can go.
package main

import (
	"fmt"
	"iter"
	"reflect"
)

func gen[T any](v T) string { return fmt.Sprint(reflect.TypeOf(v)) }

func kind[T any](v T) string {
	switch any(v).(type) {
	case chan int:
		return "both"
	case <-chan int:
		return "recv"
	case chan<- int:
		return "send"
	}
	return "other"
}

type C chan int
type N struct {
	next *N
	r    <-chan int
	w    chan<- int
}

func two() (chan int, chan int)             { return make(chan int, 1), make(chan int, 2) }
func ok2() (chan int, bool)                 { return make(chan int, 1), true }
func three() (chan int, int, error)         { return make(chan int, 1), 7, nil }
func par[T any](n int) (chan T, chan T)     { return make(chan T, n), make(chan T, n) }
func fwd[T any](n int) (<-chan T, chan<- T) { return par[T](n) }
func (n *N) both() (chan int, C)            { return make(chan int), make(C) }
func (n *N) fw() (<-chan int, chan<- int)   { return n.both() }

func seq() iter.Seq[chan int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(y func(chan int) bool) { y(make(chan int)) }
	return walk
}
func seq2() iter.Seq2[chan int, C] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(y func(chan int, C) bool) { y(make(chan int), make(C)) }
	return walk
}

func show(r <-chan int, w chan<- int) { fmt.Println(gen(r), gen(w), kind(r), kind(w), len(r), cap(w)) }
func param(r <-chan int, w chan<- int) {
	r, w = two()
	show(r, w)
	func() { r, w = (&N{}).both(); show(r, w) }()
	show(r, w)
}
func vari(xs ...<-chan int) {
	for _, x := range xs {
		fmt.Print(gen(x), " ")
	}
	fmt.Println()
}
func result() (r <-chan int, w chan<- int, err error) {
	r, _, err = three()
	_, w = two()
	defer func() { r, w = two() }()
	return
}

func main() {
	slots()

	var r <-chan int
	var w chan<- int
	var ok bool
	m := map[string]chan int{"a": make(chan int)}
	if r, ok = m["a"]; ok {
		fmt.Println("if", gen(r), kind(r))
	}
	if r, ok = ok2(); ok {
		fmt.Println("if call", gen(r), kind(r))
	} else if r, w = two(); r != nil {
		fmt.Println("no")
	}
	switch r, w = two(); {
	default:
		show(r, w)
	}
	i := 0
	for r, w = two(); i < 3; r, w = (&N{}).both() {
		show(r, w)
		i++
	}
	for r, ok = m["a"]; i < 5; r, ok = ok2() {
		fmt.Println("for", gen(r), ok)
		i++
	}
	var a any
	r, a = two()
	fmt.Println("mixed any", gen(r), gen(a))
	var e error
	var n any
	r, n, e = three()
	fmt.Println("mixed iface", gen(r), gen(n), e)
	r, x := two()
	fmt.Println("redeclare", gen(r), gen(x), cap(x))
	r, x = x, make(chan int, 9)
	fmt.Println("parallel", gen(r), gen(x))
	r, w = x, x
	show(r, w)
	nd := &N{next: &N{}}
	nd.r, nd.next.w = two()
	show(nd.r, nd.next.w)
	nd.r, nd.w = nd.fw()
	show(nd.r, nd.w)
	for r = range seq() {
		fmt.Println("seq", gen(r))
	}
	for r, w = range seq2() {
		show(r, w)
	}
	for _, w = range seq2() {
		fmt.Println("seq2", gen(w))
	}
	for i, r = range []chan int{make(chan int), make(chan int)} {
		fmt.Println("slice", i, gen(r))
	}
	for i, r = range [2]C{} {
		fmt.Println("array", i, gen(r), r == nil)
	}
	for r, w = range map[chan int]C{make(chan int): nil} {
		show(r, w)
	}
	g1, g2 := fwd[string](3)
	fmt.Println("generic", gen(g1), gen(g2), cap(g1))
	var s1, s2 chan<- string = par[string](2)
	fmt.Println("generic var", gen(s1), gen(s2))
	param(two())
	vari(two())
	vari(par[int](1))
	r, w, e = result()
	show(r, w)
	h := func() (<-chan int, chan<- int) { a, b := two(); return a, b }
	r, w = h()
	show(r, w)
	h = func() (<-chan int, chan<- int) { return two() }
	show(h())
	ch := make(chan C, 3)
	ch <- make(C, 4)
	ch <- make(C, 4)
	ch <- nil
	r, ok = <-ch
	fmt.Println("recv", gen(r), ok, cap(r))
	select {
	case w, ok = <-ch:
		fmt.Println("select", gen(w), ok, cap(w))
	}
	select {
	case nd.r = <-ch:
		fmt.Println("select nil", gen(nd.r), nd.r == nil)
	}
	mr := map[string]<-chan int{}
	mr["x"], ok = m["a"]
	mr["y"], mr["z"] = two()
	for _, k := range []string{"x", "y", "z"} {
		fmt.Println(k, gen(mr[k]), fmt.Sprintf("%T", mr[k]))
	}
	pr := &r
	*pr, w = two()
	show(*pr, w)
	fmt.Println(gen(pr))
	c := make(chan int, 1)
	d := func() (chan int, chan int) { return c, c }
	r, w = d()
	w <- 5
	fmt.Println(<-r, r == c, w == c)
	go func(r <-chan int, w chan<- int) { w <- 6 }(d())
	fmt.Println(<-c)
}
