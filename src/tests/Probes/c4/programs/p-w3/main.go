package main

import (
	"fmt"
	"w3/lib"
)

type my struct{}

func (my) Decode() string { return "iface" }

type WI struct{ lib.Decoder }
type I1 struct {
	lib.Far
	WI
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	i := I1{WI: WI{my{}}}
	p("I1", i, i.Decode())
	p("&I1", &i, "")
}
