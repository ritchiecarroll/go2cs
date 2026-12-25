package main

import "fmt"

type T struct{ name string }

func (t *T) ptr(a, b int) { fmt.Println("ptr", t.name, a, b) }
func (t T) val(a, b int)  { fmt.Println("val", t.name, a, b) }

type I interface{ ptr(a, b int) }

type H struct {
	p *T
	v T
	i I
	s []*T
	f func(int, int)
}

var h *H

func hp() *H { fmt.Print("hp "); return h }
func reset() {
	h = &H{p: &T{"old p"}, v: T{"old v"}, i: &T{"old i"}, s: []*T{{"old s"}}}
	h.f = func(a, b int) { fmt.Println("old f", a, b) }
}
func ch2() (int, int) { ch1(); return 1, 2 }
func ch1() int {
	fmt.Print("ch ")
	h.p, h.v, h.i, h.s[0] = &T{"new p"}, T{"new v"}, &T{"new i"}, &T{"new s"}
	h.f = func(a, b int) { fmt.Println("new f", a, b) }
	return 1
}
func tw(a, b int) (int, int) { return a, b }
func arrs() *[2]T { fmt.Print("arrs "); return &arr }

var arr [2]T

func main() {
	for _, f := range []func(){
		func() { hp().p.ptr(ch2()) }, func() { hp().p.ptr(ch1(), 2) },
		func() { hp().p.val(ch2()) }, func() { hp().p.val(ch1(), 2) },
		func() { hp().v.ptr(ch2()) }, func() { hp().v.ptr(ch1(), 2) },
		func() { hp().v.val(ch2()) }, func() { hp().v.val(ch1(), 2) },
		func() { hp().i.ptr(ch2()) }, func() { hp().i.ptr(ch1(), 2) },
		func() { hp().s[0].ptr(ch2()) }, func() { hp().s[0].ptr(ch1(), 2) },
		func() { hp().f(ch2()) }, func() { hp().f(ch1(), 2) },
		func() { (*hp()).f(ch2()) }, func() { (*hp()).f(ch1(), 2) },
		func() { h.p.ptr(ch2()) }, func() { h.p.ptr(ch1(), 2) },
		func() { h.v.val(ch2()) }, func() { h.v.val(ch1(), 2) },
		func() { h.i.ptr(ch2()) }, func() { h.i.ptr(ch1(), 2) },
		func() { h.f(ch2()) }, func() { h.f(ch1(), 2) },
	} {
		reset()
		f()
	}
}
