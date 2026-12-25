package main

import (
	"fmt"
	"w2/lib"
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

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("P", &P{}, (&P{}).Decode())
	p("P2", &P2{PFar: &lib.PFar{}}, "")
	p("P3", P3{WPN: &WPN{}}, "")
	p("&P3", &P3{WPN: &WPN{}}, "")
}
