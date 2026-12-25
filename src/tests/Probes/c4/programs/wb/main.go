package main

import "example.com/wb/lib"

type Al = lib.X
type A struct{ lib.X }
type B struct {
	*Al
	A
	K int
}

func main() { println(B{}.K) }
