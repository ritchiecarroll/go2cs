package main

import "example.com/wh/lib"

type A struct{ lib.X }
type B struct {
	lib.D
	A
	K int
}

func main() { println(B{}.K) }
