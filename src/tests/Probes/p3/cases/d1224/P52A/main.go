// The struct below holds a wider interface than the one asked for.
package main

import (
	"fmt"

	"P52A/lib"
)

type overHolds struct{ *lib.HoldsBig }
type overNamed struct{ *lib.NamedBig }
type overValue struct{ lib.HoldsBig }

func main() {
	d := lib.Door{N: "d"}
	hb := lib.HoldsBig{Big: d}
	nb := lib.NamedBig(hb)
	a, b, c := overHolds{&hb}, overNamed{&nb}, overValue{hb}
	fmt.Println(1, lib.Use(a), "|", lib.Use(&a), "|", lib.UseBig(a), "|", lib.UseBig(&a))
	fmt.Println(2, lib.Use(b), "|", lib.Use(&b), "|", lib.UseBig(b), "|", lib.UseBig(&b))
	fmt.Println(3, lib.Use(c), "|", lib.Use(&c), "|", lib.UseBig(c), "|", lib.UseBig(&c))
}
