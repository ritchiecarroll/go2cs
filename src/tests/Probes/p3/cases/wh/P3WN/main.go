package main

import (
	"fmt"

	"P3WN/base"
	"P3WN/lib"
)

func main() {
	h := lib.Make()
	var h2 lib.Hold[base.Box, int] = h
	h2.V.N = 4
	fmt.Println(h.First(), h2.First(), lib.Show(h2))
	var a any = h
	_, ok := a.(lib.Hold[base.Box, int])
	fmt.Printf("%v %T\n", ok, a)
}
