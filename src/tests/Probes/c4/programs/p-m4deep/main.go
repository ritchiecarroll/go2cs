package main

import (
	"fmt"
	"m4deep/lib"
	"m4deep/lib2"
)

type WN struct{ lib.Near }
type WWN struct{ WN }
type WS struct{ lib.Shallow }
type WWS struct{ WS }
type W3S struct{ WWS }
type WF struct{ lib.Far }
type WZ struct{ lib2.Z }

type A struct { lib.Far; WN }
type A2 struct { WN; lib.Far }
type B struct { lib.Far; WWN }
type C struct { lib.Near; WS }
type C2 struct { lib.Near; WWS }
type D struct { WF; lib.Shallow }
type E struct { lib.Far; W3S }
type F struct { lib.Far; lib.Shallow }
type G struct { lib.Shallow; lib.Far }
type H struct { lib2.Z; WS }
type J struct { WZ; lib.Far }
type L struct { W3S; lib.Far; M0 }
type M0 struct{ M1 }
type M1 struct{ M2 }
type M2 struct{ WN }
type K struct { *lib.Far; WN }

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("A", A{}, A{}.Decode())
	p("A2", A2{}, A2{}.Decode())
	p("C2", C2{}, C2{}.Decode())
	p("D", D{}, D{}.Decode())
	p("F", F{}, F{}.Decode())
	p("G", G{}, G{}.Decode())
	p("H", H{}, H{}.Decode())
	k := K{Far: &lib.Far{}}
	p("K", k, k.Decode())
	p("&A", &A{}, "")
	x := any(A{})
	p("assert", x.(lib.Decoder), "")
}
