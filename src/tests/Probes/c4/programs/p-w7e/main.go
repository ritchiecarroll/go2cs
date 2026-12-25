package main

import (
	"fmt"
	"w7e/lib"
)

var keep *string

type X struct{ s string }

func (x *X) Decode() string { keep = &x.s; return "x" }

func p(n string, d lib.Decoder) { fmt.Println(n, d.Decode()) }

type L2 struct{ X }
type LX struct{ L2 }
type L4 struct{ LX }
type L5 struct{ L4 }
type W struct { lib.PNear }
type S struct { W }
func main() { p("nest", &S{}) }
