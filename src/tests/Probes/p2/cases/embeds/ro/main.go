package main

import (
	"fmt"

	"example.com/probe/lib"
)

type T struct{ lib.Outer }

func (T) m() string { return "T.m" }

type U struct{ lib.Outer }
type P struct{ lib.POuter }

func (P) m() string { return "P.m" }

type PP struct{ *lib.Outer }

func (*PP) m() string { return "PP.m" }

type W struct{ lib.Own }

func (W) m() string { return "W.m" }

type N struct{ lib.Named }

func (N) m() string { return "N.m" }

type G struct{ lib.Gen[int] }

func (G) m() string { return "G.m" }

type T2 struct{ lib.Outer2 }

func (T2) m() string { return "T2.m" }

type T4 struct{ *lib.Outer4 }

func (T4) m() string { return "T4.m" }

type D struct{ T }
type E[X any] struct {
	T
	x X
}
type mine interface{ m() string }

func show(name string, vs ...any) {
	fmt.Print(name)
	for _, v := range vs {
		_, ok := v.(mine)
		fmt.Print(" | ", lib.Is(v), " ", lib.IsJ(v), " ", ok)
	}
	fmt.Println()
}

func main() {
	o := lib.New()
	show("T", T{o}, &T{o})
	show("U", U{o}, &U{o})
	show("P", P{lib.NewP()}, &P{lib.NewP()})
	show("PP", PP{&o}, &PP{&o})
	show("W", W{lib.NewOwn()}, &W{lib.NewOwn()})
	show("N", N{lib.NewNamed()}, &N{lib.NewNamed()})
	show("G", G{lib.NewGen()}, &G{lib.NewGen()})
	show("D", D{T{o}}, &D{T{o}})
	show("E", E[int]{T{o}, 1}, &E[int]{T{o}, 1})
	show("lib", o, &o, lib.NewP(), lib.NewOwn(), lib.NewNamed(), lib.NewGen())
	fmt.Println(lib.Call(T{o}), lib.Call(&T{o}), lib.Call(U{o}), lib.Call(&P{lib.NewP()}), lib.Call(&PP{&o}))
	fmt.Println(lib.Call(W{lib.NewOwn()}), lib.Call(&W{lib.NewOwn()}), lib.Call(N{lib.NewNamed()}), lib.Call(G{lib.NewGen()}), lib.Call(E[int]{T{o}, 1}))
	fmt.Println(lib.Call(o), lib.Call(&o), lib.Call(lib.NewNamed()))
	o4 := lib.New4()
	show("T2", T2{lib.New2()}, &T2{lib.New2()})
	show("T4", T4{&o4}, &T4{&o4})
	show("lib2", lib.New2(), &o4, struct{ lib.Outer }{o}, struct{ lib.Outer4 }{o4})
	fmt.Println(lib.Call(T2{lib.New2()}), lib.Call(T4{&o4}), lib.Call(&o4))
	var j lib.J = T4{&o4}
	fmt.Println(lib.IsJ(j), j.(T4).m())
}
