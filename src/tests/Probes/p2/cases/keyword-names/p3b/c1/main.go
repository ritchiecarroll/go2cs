package main

import (
	"fmt"

	"example.com/probe/far"
	"example.com/probe/lib"
)

type overNamed struct{ *lib.Named }
type overFar struct{ *far.Far }

func main() {
	h := &lib.Holds{Gate: lib.Door{N: "d"}}
	a := overNamed{(*lib.Named)(h)}
	b := overFar{&far.Far{Holds: h}}
	fmt.Println(lib.Use(a), "|", lib.Use(&a))
	fmt.Println(lib.Use(b), "|", lib.Use(&b))
}
