package main

import (
	"fmt"
	"ld/lib"
)

type LA struct{ lib.A }

type T_LA_MM struct {
	LA
	lib.MM
}
type T_M_MM struct {
	lib.M
	lib.MM
}
type T_N_MM struct {
	lib.N
	lib.MM
}

func main() {
	a := T_LA_MM{LA{lib.V("LA")}, lib.MM{M: lib.M{A: lib.V("MM")}}}
	b := T_M_MM{lib.M{A: lib.V("M")}, lib.MM{M: lib.M{A: lib.V("MM")}}}
	c := T_N_MM{lib.N{V: "N"}, lib.MM{M: lib.M{A: lib.V("MM")}}}
	for _, x := range []lib.A{a, &a, b, &b, c, &c} {
		fmt.Println(x.Dec())
	}
	fmt.Println(a.Dec(), b.Dec(), c.Dec(), a.A == nil, b.A == nil)
}
