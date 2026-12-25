package main

import (
	"fmt"
	"z1a/lib"
)

func p(n string, d lib.Decoder) { fmt.Println(n, d.Decode()) }

type WN struct{ lib.Near }
type WG[T any] struct { lib.Near; v T }
type PG[T any] struct { lib.PNear; v T }
type AH struct { WG[int] }
func main() { p("AH", AH{}); fmt.Println(AH{}.Decode()) }
