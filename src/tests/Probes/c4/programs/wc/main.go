package main

import "example.com/wc/lib"

type A struct{ lib.X }
type C struct{ A }
type B struct {
	lib.X
	C
}

func main() { println(B{}.K) }
