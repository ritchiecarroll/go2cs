package main

import (
	"fmt"
	"z1d/lib"
)

func p(n string, d lib.Decoder) { fmt.Println(n, d.Decode()) }

type WN struct{ lib.Near }
type WG[T any] struct { lib.Near; v T }
type PG[T any] struct { lib.PNear; v T }
type AG struct { lib.Far; *WG[int] }
func main() { a := AG{WG: &WG[int]{}}; p("AG", a); p("AG", &a); fmt.Println(a.Decode()) }
