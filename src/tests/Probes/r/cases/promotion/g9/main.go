package main

import (
	"fmt"

	"g9/lib"
)

type mid struct{ lib.Sealed }
type low struct{ mid }
type open struct{ lib.Open }
type own struct{}

func (own) Decode() string { return "own" }

// The struct's method lies one level above the interface's, or the other way round.
type A struct {
	mid
	lib.V
}
type B struct {
	lib.V
	low
}
type C struct {
	mid
	own
}
type D struct {
	open
	lib.V
}
type E struct {
	open
	own
}
type F struct {
	lib.Holder
	lib.V
}
type G struct {
	low
	*lib.P
}
type H struct {
	inV
	mid
}
type inV struct{ lib.V }
type I struct {
	lib.Sealed
	inV
}
type J struct {
	mid
	lib.Open
}
type K[T any] struct {
	mid
	lib.V
	t T
}
type overA A
type openDecl struct{ lib.Open }

func (openDecl) Decode() string { return "declared" }

type L struct {
	open
	belowDecl
}
type belowDecl struct{ openDecl }

func show(name string, v, p any) {
	d, ok := v.(lib.Open)
	s := "none"
	if ok {
		s = d.Decode()
	}
	fmt.Println(name, "|", lib.Try(v), "|", lib.Try(p), "|", s)
}

func main() {
	v, w := lib.V{N: "v"}, lib.V{N: "w"}
	m, o := mid{w}, open{w}
	a := A{m, v}
	fmt.Println(a.Decode(), B{v, low{m}}.Decode(), C{mid: m}.Decode(), D{o, v}.Decode(), E{open: o}.Decode(), F{lib.Holder{Sealed: w}, v}.Decode())
	fmt.Println(G{low{m}, &lib.P{}}.Decode(), I{v, inV{w}}.Decode(), J{m, v}.Decode(), K[int]{mid: m, V: v}.Decode())
	f, g := a.Decode, A.Decode
	fmt.Println(f(), g(a), lib.Open(a).Decode())
	show("A", a, &a)
	show("B", B{v, low{m}}, &B{v, low{m}})
	show("C", C{mid: m}, &C{mid: m})
	show("D", D{o, v}, &D{o, v})
	show("E", E{open: o}, &E{open: o})
	show("F", F{lib.Holder{Sealed: w}, v}, &F{lib.Holder{Sealed: w}, v})
	show("G", G{low{m}, &lib.P{}}, &G{low{m}, &lib.P{}})
	show("H", H{inV{v}, m}, &H{inV{v}, m})
	show("I", I{v, inV{w}}, &I{v, inV{w}})
	show("J", J{m, v}, &J{m, v})
	show("K", K[int]{mid: m, V: v}, &K[int]{mid: m, V: v})
	show("overA", overA{m, v}, &overA{m, v})
	show("L", L{open: o}, &L{open: o})
}
