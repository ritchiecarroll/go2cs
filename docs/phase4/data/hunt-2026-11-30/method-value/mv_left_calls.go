package main

import "fmt"

var trace []string

func note(s string) { trace = append(trace, s) }

type C struct{ n int }

func (c C) Get() int                  { return c.n }
func (c C) Add(d int) int             { return c.n + d }
func h() int                          { note("h"); return 3 }
func mk() C                           { note("mk"); return C{5} }
func use4(a int, f func() int) int    { return a + f() }
func use5(a int, f func(int) int) int { return f(a) }
func twice(f func() int) int          { return f() + f() }

type H struct {
	a int
	f func() int
}

func ret() (int, func() int) { return h(), mk().Get }

func flush(tag string, v ...any) { fmt.Println(tag, trace, v); trace = nil }

func main() {
	r := use4(h(), mk().Get)
	flush("arg", r)
	a, f := h(), mk().Get
	flush("define", a, f())
	var x int
	var k func() int
	x, k = h(), mk().Get
	flush("assign", x, k())
	sum := h() + twice(mk().Get)
	flush("sum", sum)
	flush("params", use5(h(), mk().Add))
	ra, rf := ret()
	flush("return", ra, rf())
	hv := H{h(), mk().Get}
	flush("literal", hv.a, hv.f())
	ch := make(chan C, 1)
	ch <- C{7}
	flush("recv", use5(h(), (<-ch).Add))
	func() {
		defer func() { flush("defer", trace) }()
		defer use4(h(), mk().Get)
	}()
}
