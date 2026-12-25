package main

import (
	"fmt"
	"v2f/lib"
)

type X struct{ s string }

func (X) Decode() string { return "x" }

type L2 struct{ X }
type L3 struct{ L2 }
type L4 struct{ L3 }
type L5 struct{ L4 }
type WN struct{ lib.Near }
type WWN struct{ WN }
type S struct { lib.HI; lib.Far }

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
s := S{HI: lib.NewHI()}; fmt.Println(s.Decode()); fmt.Println(any(s).(lib.Decoder).Decode()); p("S", s, "")
}
