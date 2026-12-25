package main

import (
	"fmt"
	"z1c/lib"
)

func p(n string, d lib.Decoder) { fmt.Println(n, d.Decode()) }

type WN struct{ lib.Near }
type WG[T any] struct { lib.Near; v T }
type PG[T any] struct { lib.PNear; v T }
type AG struct { lib.PFar; PG[int] }
func main() { var a AG; p("AG", &a); fmt.Println(a.Decode()) }
