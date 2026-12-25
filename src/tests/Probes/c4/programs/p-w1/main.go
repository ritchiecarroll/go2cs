package main

import (
	"fmt"
	"w1/lib"
	"w1/lib2"
)

type WN struct{ lib.Near }
type A struct {
	lib.Far
	WN
}
type A2 struct {
	WN
	lib.Far
}
type K struct {
	*lib.Far
	WN
}
type H struct {
	lib2.Z
	WN
}
type KW struct {
	lib.Far
	*WN
}

// One embed holds both.
type OuterA struct{ A }

// A local method deeper than another package's.
type X struct{ s string }

func (X) Decode() string { return "x" }

type L2 struct{ X }
type LX struct{ L2 }
type WD struct{ lib.Direct }
type R1 struct {
	LX
	WD
}
type R2 struct {
	lib.Far
	LX
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("A", A{}, A{}.Decode())
	p("&A", &A{}, (&A{}).Decode())
	p("A2", A2{}, A2{}.Decode())
	k := K{Far: &lib.Far{}}
	p("K", k, k.Decode())
	p("H", H{}, H{}.Decode())
	kw := KW{WN: &WN{}}
	p("KW", kw, kw.Decode())
	p("OuterA", OuterA{}, OuterA{}.Decode())
	p("R1", R1{}, R1{}.Decode())
	p("R2", R2{}, R2{}.Decode())
	x := any(A{})
	p("assert", x.(lib.Decoder), "")
	f := A{}.Decode
	fmt.Println(f(), A.Decode(A{}))
}
