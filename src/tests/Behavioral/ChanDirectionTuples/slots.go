package main

import (
	"fmt"
	"reflect"
)

func mixed() (chan int, error) { return make(chan int, 1), nil }
func defd() (C, C)             { return make(C, 1), make(C) }
func nested() (<-chan chan int, func() chan int) {
	return make(chan chan int, 1), func() chan int { return make(chan int) }
}

var P1, P2 <-chan int = two()
var D1, D2 chan<- int = defd()
var _, P3 <-chan int = two()

func typ(name string, vs ...any) {
	fmt.Print(name)
	for _, v := range vs {
		fmt.Print(" ", v)
	}
	fmt.Println()
}

func ptr[T any](p *T) string  { return fmt.Sprint(reflect.TypeOf(p), reflect.TypeOf(*p)) }
func sl[T any](v ...T) string { return fmt.Sprint(reflect.TypeOf(v[0]), reflect.TypeOf(v[1])) }

func forward() (<-chan int, chan<- int) { return two() }
func forwardNamed() (r <-chan int, err error) {
	r, err = mixed()
	return
}
func forward3() (a, b <-chan int)         { return two() }
func forwardErr() (<-chan int, error)     { return mixed() }
func take(a <-chan int, b chan<- int)     { typ("take", gen(a), gen(b)); fmt.Println(cap(a), cap(b)) }
func takeV(a <-chan int, b ...<-chan int) { typ("takeV", gen(a), gen(b[0])) }
func takeAny(a, b any)                    { typ("takeAny", gen(a), gen(b)) }

type S struct {
	R <-chan int
	W chan<- int
}

func slots() {
	typ("package", gen(P1), gen(P2), gen(D1), gen(D2), gen(P3))
	fmt.Println(gen(P1), gen(D1), cap(P1), cap(P2))
	var l1, l2 <-chan int = two()
	typ("local", gen(l1), gen(l2))
	var e1, e2 <-chan int = two()
	pe := &e1
	typ("escaped", gen(e1), gen(e2), gen(*pe), gen(pe))
	var d1, d2 <-chan int = defd()
	typ("defined", gen(d1), gen(d2))
	var r <-chan int
	var w chan<- int
	r, w = two()
	typ("assign", gen(r), gen(w))
	r, w = defd()
	typ("assign defined", gen(r), gen(w))
	var s S
	s.R, s.W = two()
	typ("field", gen(s.R), gen(s.W))
	arr := make([]<-chan int, 2)
	arr[0], arr[1] = two()
	typ("element", gen(arr[0]), gen(arr[1]))
	m := map[string]<-chan int{}
	m["a"], m["b"] = two()
	typ("map element", gen(m["a"]), gen(m["b"]))
	a, b := forward()
	typ("forward", gen(a), gen(b))
	fr, err := forwardNamed()
	typ("named", gen(fr), gen(err))
	fe, err := forwardErr()
	typ("forward err", gen(fe), gen(err))
	take(two())
	takeV(two())
	takeAny(two())
	func(a <-chan int, b any) { typ("literal", gen(a), gen(b)) }(two())

	src := map[string]chan int{"x": make(chan int)}
	var ok bool
	r, ok = src["x"]
	typ("map ok", gen(r), gen(ok))
	cc := make(chan chan int, 5)
	for range 5 {
		cc <- make(chan int)
	}
	r, ok = <-cc
	typ("receive ok", gen(r), gen(ok))
	r = <-cc
	typ("receive", gen(r))
	var x any = make(chan int)
	r, ok = x.(chan int)
	typ("assert ok", gen(r), gen(ok))
	r = x.(chan int)
	typ("assert", gen(r))
	select {
	case r = <-cc:
		typ("select", gen(r))
	}
	select {
	case r, ok = <-cc:
		typ("select ok", gen(r), gen(ok))
	}
	for _, r = range []chan int{make(chan int)} {
		typ("range", gen(r))
	}
	for w = range map[chan int]bool{make(chan int): true} {
		typ("range key", gen(w))
	}
	for r = range cc {
		typ("range chan", gen(r))
		break
	}
	var v1, vok any = src["x"]
	typ("any map ok", gen(v1), gen(vok))
	f := func() (r <-chan int, w chan<- int) { return two() }
	f1, f2 := f()
	typ("literal forward", gen(f1), gen(f2))
	var i1, i2 interface{} = forward()
	typ("any", gen(i1), gen(i2))
	a1, a2 := []<-chan int{r}, [1]chan<- int{w}
	typ("containers", gen(a1[0]), gen(a2[0]))
	var rr <-chan int = func() chan int { return make(chan int) }()
	typ("call", gen(rr))
	p := new(<-chan int)
	*p, ok = src["x"]
	typ("pointer", gen(*p))
	fmt.Println(sl(two()), sl(forward3()), ptr(&e1), ptr(&r), ptr(&P1))
	n1, n2 := nested()
	typ("nested", gen(n1), gen(n2))
	func() {
		defer func(a <-chan int, b chan<- int) { typ("defer", gen(a), gen(b)) }(two())
	}()
}
