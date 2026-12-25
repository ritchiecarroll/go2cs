package main

import (
	"fmt"

	"example.com/probe/lib"
)

type overOver struct{ lib.OverNamed }

func main() {
	h := lib.Named{Gate: lib.Door{N: "d"}}
	a := overOver{lib.OverNamed{Named: &h}}
	fmt.Println(lib.Use(a), "|", lib.Use(&a), "|", lib.Is(a), "|", lib.Is(&a))
}
