package main

import (
	"fmt"

	"example.com/clg/lib"
)

type A struct{ x int }
type B struct{ lib.Base }
type T struct {
	*A
	lib.Str
	*B
}

func main() {
	var d lib.Decoder = T{&A{}, lib.Str{}, &B{}}
	fmt.Println(d.Dec())
}
