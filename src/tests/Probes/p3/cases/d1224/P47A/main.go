package main

import (
	"fmt"

	"P47A/lib"
)

type a1 struct{ lib.Door }
type a2 struct{ *lib.Door }
type a3 struct{ *lib.PDoor }
type b1 struct{ lib.Holds }
type b2 struct{ *lib.Holds }
type c1 struct{ lib.HoldsPointer }
type c2 struct{ *lib.HoldsPointer }
type c3 struct{ lib.HoldsValue }
type c4 struct{ *lib.HoldsValue }
type d1 struct{ *lib.Three }
type e1 struct{ lib.Mixed }
type e2 struct{ *lib.Mixed }
type f1 struct{ *lib.Both }
type g1 struct{ *c2 }
type h1 struct {
	*lib.Holds
	tag string
}

func (h h1) Name() string { return "own " + h.tag }

func main() {
	d := lib.Door{N: "d"}
	h := &lib.Holds{Gate: d}
	hp := &lib.HoldsPointer{Holds: h}
	// 1: the other package's struct has the methods itself
	v1, v2, v3 := a1{d}, a2{&d}, a3{&lib.PDoor{N: "p"}}
	fmt.Println(1, lib.Use(v1), "|", lib.Use(&v1), "|", lib.Use(v2), "|", lib.Use(&v2), "|", lib.Use(v3), "|", lib.Use(&v3))
	// 2: its struct has the interface as a field
	w1, w2 := b1{*h}, b2{h}
	fmt.Println(2, lib.Use(w1), "|", lib.Use(&w1), "|", lib.Use(w2), "|", lib.Use(&w2))
	// 3: the interface lies below two of its structs
	x1, x2, x3, x4 := c1{*hp}, c2{hp}, c3{lib.HoldsValue{Holds: *h}}, c4{&lib.HoldsValue{Holds: *h}}
	fmt.Println(3, lib.Use(x1), "|", lib.Use(&x1), "|", lib.Use(x2), "|", lib.Use(&x2))
	fmt.Println(3, lib.Use(x3), "|", lib.Use(&x3), "|", lib.Use(x4), "|", lib.Use(&x4))
	// 4: below three, and below this package's own struct
	y1 := d1{&lib.Three{HoldsPointer: hp}}
	y2 := g1{&x2}
	fmt.Println(4, lib.Use(y1), "|", lib.Use(&y1), "|", lib.Use(y2), "|", lib.Use(&y2))
	// 5: the door's methods beside a field; the interface and a door at two depths
	z1, z2 := e1{lib.Mixed{Door: d, Extra: 1}}, e2{&lib.Mixed{Door: lib.Door{N: "m"}}}
	z3 := f1{&lib.Both{Gate: lib.Door{N: "outer"}, Inner: lib.Inner{Door: lib.Door{N: "inner"}}}}
	fmt.Println(5, lib.Use(z1), "|", lib.Use(&z1), "|", lib.Use(z2), "|", lib.Use(&z2), "|", lib.Use(z3), "|", lib.Use(&z3))
	// 6: this package's own method beside the promoted ones
	o := h1{h, "t"}
	fmt.Println(6, lib.Use(o), "|", lib.Use(&o))
}
