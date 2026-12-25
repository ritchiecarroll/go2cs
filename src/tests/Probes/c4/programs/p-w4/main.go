package main

import (
	"fmt"
	"w4/lib"
)

type WN struct{ lib.Near }
type G[T any] struct {
	lib.Far
	WN
	v T
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("G", G[int]{}, G[int]{}.Decode())
	p("&G", &G[int]{}, "")
}
