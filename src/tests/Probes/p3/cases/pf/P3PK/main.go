package main

import (
	"fmt"

	"P3PK/lib"
)

// The smallest form: Args' Label two down, Over2's, behind W, three down.
type W struct{ lib.Over2 }
type S1 struct {
	lib.Args
	W
}

// A type of the program defined over the library's defined type.
type LO lib.OverArgs
type LO2 lib.Over2
type WL struct{ LO }
type WL2 struct{ LO2 }
type S11 struct {
	lib.Args
	WL
}
type S12 struct {
	lib.Args
	WL2
}

func main() {
	s1 := S1{lib.NewArgs("args"), W{lib.NewOver2("over2")}}
	fmt.Println("1", s1.Label, s1.W.Label)

	s11 := S11{lib.NewArgs("args"), WL{LO(lib.NewOver("lo"))}}
	s11.Label += "+"
	fmt.Println("2", s11.Label, s11.Count, s11.Args.Label, s11.WL.Label)

	s12 := S12{lib.NewArgs("args"), WL2{LO2(lib.NewOver2("lo2"))}}
	s12.Label += "+"
	fmt.Println("3", s12.Label, s12.Count, s12.Args.Label, s12.WL2.Label)
}
