// Package tail: a variadic method that a struct has from an embed, asked for by the package that declares it. The assertion holds, and the call reads the
// embedded fields as they are then.
package tail

import (
	"fmt"

	"ForeignPromotionAtRunTime/tail/lib"
)

type A struct{ lib.S }
type B struct{ *lib.S }
type C struct{ lib.P }
type D struct{ *lib.P }
type E struct{ lib.Mid }
type F struct{ *lib.MidP }
type G struct{ lib.Hold }
type H struct{ lib.Arger }
type I struct{ *A }
type J[T any] struct{ lib.G[T] }
type K struct{ *lib.G[string] }
type Q struct{ *lib.L }
type R struct{ lib.L }
type own struct{ lib.S }

func (own) arg(int, string, ...int) string { return "own" }

func try(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	fmt.Println(n, f())
}

func Run() {
	s, p := &lib.S{N: 1}, &lib.P{N: 10}
	for i, v := range []any{A{*s}, &A{*s}, B{s}, &B{s}, C{*p}, &C{*p}, D{p}, &D{p}, E{lib.Mid{S: *s}}, F{&lib.MidP{P: p}}, &F{&lib.MidP{P: p}},
		G{lib.Hold{Arger: *s}}, &G{lib.Hold{Arger: p}}, H{p}, &H{*s}, I{&A{*s}}, J[int]{lib.G[int]{V: 3}}, &J[string]{lib.G[string]{V: "j"}},
		K{&lib.G[string]{V: "k"}}, own{*s}, struct{ lib.S }{*s}, 5} {
		try(fmt.Sprint(i, " ", lib.Asks(v)), func() any { return lib.Call(v) })
		try(fmt.Sprint(i, " many"), func() any { return lib.Many(v) })
	}
	for i, v := range []any{B{}, &B{}, D{}, &D{}, F{}, &F{}, F{&lib.MidP{}}, G{}, H{}, &H{}, I{}, K{}, (*A)(nil), (*C)(nil), (*D)(nil)} {
		try(fmt.Sprint("nil ", i, " ", lib.Asks(v)), func() any { return lib.Call(v) })
	}
	b, d, a, h := &B{s}, &D{p}, &A{*s}, &H{*s}
	try("later b", func() any { return lib.Later(b, func() { b.S = &lib.S{N: 77} }) })
	try("later b value", func() any { return lib.Later(*b, func() { b.S.N = 78 }) })
	try("later d", func() any { return lib.Later(d, func() { d.P = &lib.P{N: 80} }) })
	try("later a", func() any { return lib.Later(a, func() { a.N = 90 }) })
	try("later a value", func() any { return lib.Later(*a, func() { a.N = 91 }) })
	try("later h", func() any { return lib.Later(h, func() { h.Arger = lib.S{N: 92} }) })
	q, r := Q{&lib.L{}}, R{}
	fmt.Println(lib.Printf(q, "%d %s", 1, "x"), q.Log(), lib.Printf(&r, "%v", nil), r.Log(), len(r.Log()), lib.Printf(r, ""))
	generic()
}
