package main

import (
	"fmt"

	"chainpin/lib"
)

type ChainOuter struct{ lib.Chain }

func main() {
	c := lib.NewChain("c")
	o := ChainOuter{c}
	var d lib.Decoder = c
	fmt.Println(c.Decode(), o.Decode(), d.Decode())
}
