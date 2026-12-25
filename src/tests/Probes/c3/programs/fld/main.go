package main

import (
	"fmt"

	"fld/lib"
)

type Namer interface{ Name() string }
type base struct{ s string }

func (b base) Name() string { return "base " + b.s }

type other struct{}

func (other) Name() string { return "FIELD" }

type a struct { // an embedded struct with the method, and a field of the interface
	base
	Namer Namer
}
type b struct { // the same over another package's
	lib.Base
	Namer lib.Namer
}
type c struct { // the embedded pointer
	*lib.PBase
	Namer lib.Namer
}
type holder struct{ Namer Namer }

func (holder) Name() string { return "holder" }

type d struct{ holder }        // the field is one struct down
type e struct{ lib.Holder }    // and in another package
type f struct{ *lib.PHolder }  // through a pointer
type g struct{ *lib.Holder }

func show(n Namer) string       { return n.Name() }
func showL(n lib.Namer) string  { return n.Name() }

func main() {
	o := other{}
	fmt.Println(show(a{base{"a"}, o}), show(&a{base{"a"}, o}))
	fmt.Println(showL(b{lib.Base{S: "b"}, o}), showL(&b{lib.Base{S: "b"}, o}))
	fmt.Println(showL(c{&lib.PBase{S: "c"}, o}), showL(&c{&lib.PBase{S: "c"}, o}))
	fmt.Println(show(d{holder{o}}), show(&d{holder{o}}))
	fmt.Println(showL(e{lib.Holder{Namer: o}}), showL(&e{lib.Holder{Namer: o}}))
	fmt.Println(showL(f{&lib.PHolder{Namer: o}}), showL(&f{&lib.PHolder{Namer: o}}))
	fmt.Println(showL(g{&lib.Holder{Namer: o}}), showL(&g{&lib.Holder{Namer: o}}))
}
