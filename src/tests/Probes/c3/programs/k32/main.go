package main

import "fmt"

type H struct {
	f  func(int, int)
	in struct{ g func(int) }
	fs []func(int)
}

func (h *H) set(s string) int {
	h.f = func(a, b int) { fmt.Println(s, a, b) }
	h.in.g = func(a int) { fmt.Println(s, a) }
	h.fs = []func(int){func(a int) { fmt.Println(s, "elem", a) }}
	return 1
}

func (h *H) run() { h.f(h.set("new"), 2) }

func main() {
	p := &H{}
	p.set("old")
	p.f(p.set("new"), 2)
	p.set("old")
	p.in.g(p.set("new"))
	p.set("old")
	p.fs[0](p.set("new"))
	p.set("old")
	p.run()
	var v H
	v.set("old")
	v.f(v.set("new"), 2)
	x := v
	x.set("old")
	y := &x
	y.f(x.set("new"), 2)
	f := func(a int) { fmt.Println("old", a) }
	f(func() int { f = func(a int) { fmt.Println("new", a) }; return 1 }())
}
