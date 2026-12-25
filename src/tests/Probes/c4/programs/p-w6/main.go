package main

import (
	"fmt"
	"w6/lib"
)

type WPN struct{ lib.PNear }
type P struct {
	lib.PFar
	WPN
}
type P2 struct {
	*lib.PFar
	WPN
}
type P3 struct {
	lib.PFar
	*WPN
}

type Only struct{ WPN }
type X struct{ s string }

var keep *string

func (x *X) Decode() string { keep = &x.s; return "x" }

type L2 struct{ X }
type LX struct{ L2 }
type L4 struct{ LX }
type L5 struct{ L4 }
type S1 struct {
	lib.PFar
	LX
}
type S2 struct {
	lib.PNear
	L5
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("P", &P{}, (&P{}).Decode())
	p("P2", &P2{PFar: &lib.PFar{}}, "")
	p("P3", P3{WPN: &WPN{}}, "")
	p("Only", &Only{}, "")
	y := any(&Only{})
	_, ok := y.(lib.Decoder)
	fmt.Println(ok)
	var s1 S1
	p("S1", &s1, s1.Decode())
	var s2 S2
	p("S2", &s2, s2.Decode())
	p("&P3", &P3{WPN: &WPN{}}, "")
}
