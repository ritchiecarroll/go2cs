package main

import (
	"fmt"
	"strings"
)

var tr []string

func note(s string) { tr = append(tr, s) }

type C struct{ n int }

func (c C) Get() int      { return c.n }
func (c C) Add(d int) int { return c.n + d }

func h() int { note("h"); return 3 }

func mk() C { note("mk"); return C{5} }

func twice(fn func() int) int { return fn() + fn() }

func use5(v int, fn func(int) int) { note(fmt.Sprint("use5 ", v, fn(1))) }

func pair() (int, func() int) { return h(), mk().Get }

func main() {
	a, f := h(), mk().Get
	_ = a + f()
	sum := h() + twice(mk().Get)
	_ = sum
	use5(h(), mk().Add)
	_, g := pair()
	_ = g
	ch := make(chan C, 1)
	ch <- C{1}
	use5(h(), (<-ch).Add)
	var x int
	var k func() int
	x, k = h(), mk().Get
	_, _ = x, k
	fmt.Println(strings.Join(tr, ","))
}
