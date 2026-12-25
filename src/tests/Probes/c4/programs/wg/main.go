package main

import "io"

type X struct {
	io.Reader
	K int
}
type A struct{ *X }
type C struct{ A }
type B struct {
	*X
	C
}

func main() { println(B{}.K) }
