package main

import "example.com/we/lib"

type A struct{ lib.X }
type B struct {
	A
	*lib.X
	K int
}

func main() { println(B{}.K) }
