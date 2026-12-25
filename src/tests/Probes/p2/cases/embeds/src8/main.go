package main

import (
	"fmt"

	"example.com/probe/lib"
	"example.com/probe/lib2"
)

type a struct{}

func (a) kind() string { return "a.kind" }

type c struct{ kind string }
type b struct{ c }
type s struct {
	a
	b
}
type sd s
type t struct{ *s }
type hx lib2.H[int]
type hy struct{ lib2.HD[string] }
type Emb struct{ lib.SD }
type EmbP struct{ *lib.S2 }

func main() {
	v := s{a{}, b{c{"f"}}}
	f := v.kind
	fmt.Println(f(), v.kind(), v.b.kind)
	d := sd(v)
	f = d.kind
	fmt.Println(f(), d.kind())
	x := t{&v}
	f = x.kind
	p := &x
	g := p.kind
	fmt.Println(f(), g())

	l := lib2.S{B: lib2.B{C: lib2.C{Kind: "k"}}}
	f = l.Kind
	pl := &l
	g = pl.Kind
	fmt.Println(f(), g(), l.B.Kind, l.Mark())
	l2 := lib.S2{A: &lib2.A{}, B: l.B}
	f = l2.Kind
	sd2 := lib.SD(l2)
	g = sd2.Kind
	fmt.Println(f(), g(), sd2.Mark())
	e := lib.E{H: &lib2.H[string]{}}
	f = e.Kind
	e.H.G.Kind = "z"
	fmt.Println(f(), e.G.Kind)
	h := hx{lib2.G[int]{Kind: 4}}
	h.Kind++
	ph := &h
	ph.Kind++
	fmt.Println(h.Kind)
	hh := hy{}
	hh.Kind += "q"
	ph2 := &hh
	ph2.Kind += "r"
	fmt.Println(hh.Kind)
	m := Emb{sd2}
	f = m.Kind
	mp := EmbP{&l2}
	g = mp.Kind
	fmt.Println(f(), g(), m.Mark(), mp.Mark())
}
