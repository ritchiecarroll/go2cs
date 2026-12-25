package main

import "fmt"

type fn = func(int, int)
type I interface{ show(a, b int) }
type P struct{ s string }

func (p *P) show(a, b int) { fmt.Println(p.s, a, b) }

type H struct {
	fs []fn
	a  any
	m  map[string]fn
	f  fn
	is []I
	ai any
}

var h *H
var key = []byte("k")

func mk(s string) fn { return func(a, b int) { fmt.Println(s, a, b) } }
func set(s string) {
	if h == nil {
		h = &H{fs: make([]fn, 2), m: map[string]fn{}, is: make([]I, 2)}
		h.a = h
	}
	h.f, h.fs[0], h.fs[1], h.m["k"], h.is[0], h.is[1], h.ai = mk(s), mk(s), mk(s), mk(s), &P{s}, &P{s}, &P{s}
}
func ch1() int        { set("new"); return 1 }
func ch2() (int, int) { set("new"); return 1, 2 }
func id(i int) int    { return i }

func main() {
	c := make(chan *H, 9)
	for i, f := range []func(){
		func() { h.fs[0:][0](ch1(), 2) }, func() { h.fs[0:][0](ch2()) },
		func() { h.a.(*H).f(ch1(), 2) }, func() { h.a.(*H).f(ch2()) },
		func() { h.fs[len(h.fs)-1](ch1(), 2) }, func() { h.fs[len(h.fs)-1](ch2()) },
		func() { h.m[string(key)](ch1(), 2) }, func() { h.m[string(key)](ch2()) },
		func() { (<-c).f(ch1(), 2) }, func() { (<-c).f(ch2()) },
		func() { func() *H { return h }().f(ch1(), 2) }, func() { func() *H { return h }().f(ch2()) },
		func() { h.fs[id(0)](ch1(), 2) }, func() { h.fs[id(0)](ch2()) },
		func() { h.is[id(0)].show(ch1(), 2) }, func() { h.is[id(0)].show(ch2()) },
		func() { h.is[0:][0].show(ch1(), 2) }, func() { h.is[0:][0].show(ch2()) },
		func() { h.ai.(I).show(ch1(), 2) }, func() { h.ai.(I).show(ch2()) },
		func() { h.is[min(len(h.is), 1)].show(ch1(), 2) }, func() { h.is[min(len(h.is), 1)].show(ch2()) },
		func() { h.fs[0](ch1(), 2) }, func() { h.fs[0](ch2()) },
		func() { (&H{f: h.f}).f(ch1(), 2) }, func() { (&H{f: h.f}).f(ch2()) },
		func() { []fn{h.f}[0](ch1(), 2) }, func() { []fn{h.f}[0](ch2()) },
	} {
		set("old")
		c <- h
		fmt.Print(i, " ")
		f()
		for len(c) > 0 {
			<-c
		}
	}
}
