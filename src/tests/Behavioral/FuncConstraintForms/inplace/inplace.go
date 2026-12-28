// Package inplace hands another package funcs over an unnamed struct that only a constraint there spells.
package inplace

import (
	"fmt"

	"FuncConstraintForms/inplace/lib"
)

type SF func(struct{ N int }) int

func (SF) Name() string { return "sf" }

type m int

func (x m) M() int { return int(x) + 1 }

func decl(s struct{ N int }) int { return s.N + 100 }

func try(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic:", e)
		}
	}()
	fmt.Println(n, f())
}

// Run runs it.
func Run() {
	try("lit", func() any { return lib.Over(func(s struct{ N int }) int { return s.N + 1 }) })
	try("defined", func() any { return lib.Over(SF(func(s struct{ N int }) int { return s.N + 2 })) })
	try("decl", func() any { return lib.Over(decl) })
	try("make", func() any { return lib.Make[SF]()(struct{ N int }{4}) })
	try("make plain", func() any { return lib.Make[func(struct{ N int }) int]()(struct{ N int }{5}) })
	try("ret", func() any { return lib.Ret(func() struct{ A, B string } { return struct{ A, B string }{"x", "y"} }) })
	try("slices", func() any { return lib.Slices(func(s []struct{ N int }) int { s[0].N = 9; return len(s) + s[0].N }) })
	try("iface", func() any { return lib.Iface(func(v interface{ M() int }) int { return v.M() }, m(4)) })
	try("meth", func() any { return lib.Meth(SF(func(s struct{ N int }) int { return s.N })) })
}
