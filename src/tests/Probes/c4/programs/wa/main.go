package main

import "example.com/wa/lib"

type A struct{ lib.X }
type B struct {
	lib.X
	A
}

func main() { println(B{}.K) }
