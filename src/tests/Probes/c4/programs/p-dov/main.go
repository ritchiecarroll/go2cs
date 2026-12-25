package main

import (
	"dov/lib"
	"fmt"
)

type A struct{ lib.V }
type B A
type C struct{ B }

func main() {
	c := C{B{lib.V{N: 3}}}
	fmt.Println(c.Get(), c.N, c.V.N)
}
