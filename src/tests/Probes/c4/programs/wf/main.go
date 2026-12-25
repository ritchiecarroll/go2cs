package main

import "io"

type X struct {
	io.Reader
	K int
}
type A struct{ X }
type B struct {
	X
	A
}

func main() { println(B{}.K) }
