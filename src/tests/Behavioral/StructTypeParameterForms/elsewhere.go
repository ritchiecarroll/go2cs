// Struct types that this package writes nowhere: the literal takes one of its own.
package main

import (
	"fmt"
	"time"

	"StructTypeParameterForms/lib"
)

func far[T lib.XY](x int) T                     { return T{Y: x} }
func fromUnion[T lib.Either](x int) T           { return T{x, 1} }
func keyed[K comparable, T lib.Keyed[K]](k K) T { return T{K: k} }

func when[T lib.When](t time.Duration) T {
	return T{T: t, G: map[string]lib.Grid{"g": {[3]int{1}}}, I: nm("i")}
}

func elsewhere() {
	e := when[lib.Event](time.Second)
	fmt.Println(e.T, e.G, e.I.Name())
	fmt.Println(far[lib.Pt](1), far[lib.Vec](2), fromUnion[lib.Pt](3), keyed[string, lib.KeyOf[string]]("k"))
}
