// form a, four embeds: the struct or the type defined over it, by pointer or by value
package main

import (
	"fmt"

	"P52G/lib"
)

type w1 struct{ *lib.HoldsBig }
type w2 struct{ *lib.NamedBig }
type w3 struct{ lib.HoldsBig }
type w4 struct{ lib.NamedBig }

func main() {
	hb := lib.HoldsBig{Big: lib.Door{N: "d"}}
	nb := lib.NamedBig(hb)
	a, b, c, d := w1{&hb}, w2{&nb}, w3{hb}, w4{nb}
	fmt.Println(1, lib.Use(a), "|", lib.Use(&a))
	fmt.Println(2, lib.Use(b), "|", lib.Use(&b))
	fmt.Println(3, lib.Use(c), "|", lib.Use(&c))
	fmt.Println(4, lib.Use(d), "|", lib.Use(&d))
	fmt.Println(5, lib.Use(hb), "|", lib.Use(&hb), "|", lib.Use(nb), "|", lib.Use(&nb))
}
