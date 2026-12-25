package main

import (
	"fmt"
	"w8/lib"
)

type WN struct{ lib.Near }
type DN WN
type S1 struct {
	lib.Far
	DN
}
type my struct{}

func (my) Decode() string { return "iface" }

type WI struct{ lib.Decoder }
type WWI struct{ WI }
type S2 struct {
	lib.Far
	WWI
}
type W struct {
	lib.Far
	WN
}
type S3 struct {
	W
	lib.PFar
}
type S4 struct {
	*W
	*lib.PFar
}
type Own struct {
	lib.Far
	WN
}

func (Own) Decode() string { return "own" }

type S5 struct {
	Own
	lib.Far
}
type TieA struct{ lib.Near }
type TieB struct{ lib.Near }
type S6 struct {
	TieA
	TieB
	lib.Direct
}
type LD struct{ lib.Decoder }
type S7 struct {
	WN
	LD
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("S1", S1{}, S1{}.Decode())
	s2 := S2{WWI: WWI{WI{my{}}}}
	p("S2", s2, s2.Decode())
	p("&S2", &s2, "")
	p("S5", S5{}, S5{}.Decode())
	p("S6", S6{}, S6{}.Decode())
	s7 := S7{LD: LD{my{}}}
	p("S7", s7, s7.Decode())
	p("&S7", &s7, "")
}
