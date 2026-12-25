package main

import (
	"fmt"

	"P3PZ/lib"
)

// exported names behind an unexported embed of lib, through a pointer.
type e struct{ lib.Pub }
type g struct{ lib.PP }
type f struct{ lib.PubDef }

func main() {
	y := &e{lib.NewPub("e")}
	y.Tag += "+"
	y.Extra++
	fmt.Println(1, y.Tag, y.Extra, lib.N(y.Pub))
	q := &g{lib.NewPP("g")}
	q.Tag += "+"
	fmt.Println(2, q.Tag, q.PP.Tag)
	z := f{lib.PubDef(lib.NewPub("f"))}
	z.Tag += "+"
	z.Extra += 4
	fmt.Println(3, z.Tag, z.Extra, z.PubDef.Tag)
}
