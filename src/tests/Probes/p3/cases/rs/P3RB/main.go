package main

import (
	"fmt"

	"P3RB/lib/qlib"
)

type text struct{}

func (text) Decode() string { return "text" }

type named struct{}

func (named) Decode() string { return "named" }

type d1 struct{ named }
type d2 struct{ d1 }

type a struct {
	qlib.Inner
	named
}
type b struct {
	qlib.Inner
	d1
}
type c struct {
	qlib.Inner
	d2
}
type d struct {
	qlib.Inner2
	d1
}
type e struct {
	qlib.Inner2
	d2
}
type f struct {
	qlib.Inner2
	qlib.DT
}
type g struct {
	qlib.Inner
	qlib.DT
}
type h struct {
	qlib.Inner
	qlib.T
}
type li struct{ qlib.Decoder }
type i struct {
	li
	d1
}
type j struct {
	li
	named
}
type k struct {
	li
	d2
}
type l struct {
	*qlib.Inner
	d2
}
type lli struct{ li }
type m struct {
	lli
	d1
}
type n struct {
	lli
	qlib.Inner
}
type cAgain c
type dAgain d
type bAgain b
type gc[T any] struct {
	qlib.Inner
	d2
	t T
}
type gd[T any] struct {
	qlib.Inner2
	d1
	t T
}
type wraps struct{ c }
type wrapsB struct{ b }

func show(name string, value any) {
	here := "no"
	if s, ok := value.(qlib.Decoder); ok {
		here = s.Decode()
	}
	kind := "none"
	switch value.(type) {
	case fmt.Stringer:
		kind = "stringer"
	case qlib.Decoder:
		kind = "decoder"
	}
	fmt.Printf("%s: %s | %s | %s | %s\n", name, qlib.IsDecoder(value), qlib.Kind(value), here, kind)
}

func main() {
	in := qlib.Inner{Decoder: text{}}
	in2 := qlib.Inner2{Inner: in}
	loc := li{text{}}

	show("a", a{Inner: in})
	show("*a", &a{Inner: in})
	fmt.Println(a{Inner: in}.Decode())
	show("b", b{Inner: in})
	show("*b", &b{Inner: in})
	show("c", c{Inner: in})
	show("*c", &c{Inner: in})
	fmt.Println(c{Inner: in}.Decode())
	show("d", d{Inner2: in2})
	show("*d", &d{Inner2: in2})
	fmt.Println(d{Inner2: in2}.Decode())
	show("e", e{Inner2: in2})
	show("*e", &e{Inner2: in2})
	show("f", f{Inner2: in2})
	show("*f", &f{Inner2: in2})
	fmt.Println(f{Inner2: in2}.Decode())
	show("g", g{Inner: in})
	show("*g", &g{Inner: in})
	show("h", h{Inner: in})
	show("*h", &h{Inner: in})
	fmt.Println(h{Inner: in}.Decode())
	show("i", i{li: loc})
	show("*i", &i{li: loc})
	show("j", j{li: loc})
	show("*j", &j{li: loc})
	fmt.Println(j{li: loc}.Decode())
	show("k", k{li: loc})
	show("*k", &k{li: loc})
	fmt.Println(k{li: loc}.Decode())
	show("l", l{Inner: &in})
	show("*l", &l{Inner: &in})
	fmt.Println(l{Inner: &in}.Decode())
	show("m", m{lli: lli{loc}})
	show("*m", &m{lli: lli{loc}})
	fmt.Println(m{lli: lli{loc}}.Decode())
	show("n", n{lli{loc}, qlib.Inner{Decoder: named{}}})
	show("*n", &n{lli{loc}, qlib.Inner{Decoder: named{}}})
	show("cAgain", cAgain{Inner: in})
	show("*cAgain", &cAgain{Inner: in})
	show("dAgain", dAgain{Inner2: in2})
	show("bAgain", bAgain{Inner: in})
	show("*bAgain", &bAgain{Inner: in})
	show("gc", gc[int]{Inner: in})
	show("*gc", &gc[string]{Inner: in})
	show("gd", gd[int]{Inner2: in2})
	show("*gd", &gd[string]{Inner2: in2})
	show("wraps", wraps{c{Inner: in}})
	show("*wraps", &wraps{c{Inner: in}})
	show("wrapsB", wrapsB{b{Inner: in}})
	show("Inner", in)
	show("*Inner2", &in2)
	show("DT", qlib.DT{})
}
