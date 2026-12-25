package main

import (
	"fmt"

	"example.com/probe/lib"
)

type x struct{ lib.HoldsWide }

func main() {
	d := lib.Door{"d"}
	v := x{lib.HoldsWide{d}}
	fmt.Println(lib.Use(v), "|", lib.Use(&v))
}
