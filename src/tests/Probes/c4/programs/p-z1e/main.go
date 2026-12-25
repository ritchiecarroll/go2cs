package main

import (
	"fmt"
	"z1e/lib"
)

func p(n string, d lib.Decoder) { fmt.Println(n, d.Decode()) }

type WN struct{ lib.Near }
type WG[T any] struct { lib.Near; v T }
type PG[T any] struct { lib.PNear; v T }
type AG struct { lib.Far; WG[int] }
func main() { var a AG; fmt.Println(a.Far, a.v) }
