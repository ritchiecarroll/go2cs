// Three imported packages named ersatz, each with `type Return interface{}`, reached under their own name in one file
// and another, under another name, and through a package that imports one of them.
package main

import (
	"fmt"

	"P40C/ersatz"
	ersatz0 "P40C/other/ersatz"
)

type box[T any] struct{ v T }

type rec struct {
	A ersatz.Return
	B ersatz0.Return
	C []ersatz.Return
	D map[string]ersatz0.Ret
}

type impl struct{}

func (impl) Pick() string { return "picked" }
func (impl) Ret() int     { return 7 }

func first(x any) (ersatz.Return, bool) { r, ok := x.(ersatz.Return); return r, ok }

func second(x any) ersatz0.Return { return x.(ersatz0.Return) }

func a() {
	r, ok := first(1)
	fmt.Println(1, r, ok, second("s"), ersatz.Of(2), ersatz0.Of(2), ersatz.All(1, "x"), ersatz0.All(2), ersatz.Return(3), ersatz0.Return("c"))

	v := rec{A: 1, B: "b", C: []ersatz.Return{1, nil}, D: map[string]ersatz0.Ret{"k": 2.5}}
	var m ersatz.Mark = ersatz.Mark{M: 4}
	var m0 ersatz0.Mark = m
	_, isMark := m0.(ersatz.Mark)
	fmt.Println(2, v, ersatz.Show(m), ersatz0.Show(m0), isMark, box[ersatz.Return]{5}, box[ersatz0.Return]{"six"}, box[ersatz0.Mark]{m}.v)

	var n ersatz.Num2 = 1 << 40
	var n0 ersatz0.Num2 = 1 << 40
	var t ersatz.Text = "t"
	t0 := ersatz0.Text("t0")
	var p ersatz.Pick = impl{}
	p0, isPick := any(impl{}).(ersatz0.Pick)
	fmt.Println(3, n, n0, fmt.Sprintf("%T %T %T %T", n, n0, t, t0), t+string(t0), p.Pick(), p0.Pick(), isPick)

	switch x := any(impl{}).(type) {
	case ersatz0.Text:
		fmt.Println(4, "text", x)
	case ersatz.Pick:
		fmt.Println(4, "pick", x.Pick(), kinds(1), kinds(ersatz0.Text("x")), kinds(ersatz.Mark{}), kinds(nil))
	}
}

func kinds(x any) string {
	switch x.(type) {
	case ersatz.Mark:
		return "mark1"
	case ersatz0.Text:
		return "text0"
	case ersatz.Return:
		return "return"
	}
	return "nil"
}

func main() {
	a()
	b()
	c()
}
