package main

import "example.com/wd/lib"

type A struct{ lib.X }
type B struct {
	A
	FileInfo int
	K int
}

func main() { println(B{}.K) }
