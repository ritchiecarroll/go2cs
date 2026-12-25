package main

import (
	"fmt"
	"w7f/lib"
)

var keep *string

type X struct{ s string }

func (x *X) Decode() string { keep = &x.s; return "x" }

func p(n string, d lib.Decoder) { fmt.Println(n, d.Decode()) }

type L2 struct{ X }
type LX struct{ L2 }
type L4 struct{ LX }
type L5 struct{ L4 }
type S struct { lib.PFar; lib.Near }
func main() { p("mix2", S{}); fmt.Println((&S{}).Decode()) }
