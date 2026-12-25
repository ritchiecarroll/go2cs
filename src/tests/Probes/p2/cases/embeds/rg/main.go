package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct{ lib.I }
type A struct{ lib.Wrap }
type B struct{ *own }

func G[X lib.I](x X) string { return "G " + x.Name() }

func main() {
	o := own{lib.V{N: "own"}}
	w := lib.NewWrap()
	a := A{w}
	b := B{&o}
	fmt.Println(lib.F(o), lib.F(w), lib.F(a), lib.F(b))
	fmt.Println(lib.F(&o), lib.F(&w), lib.F(&a), lib.F(&b))
	fmt.Println(G(o), G(w), G(a), G(b))
	fmt.Println(G(&o), G(&w), G(&a), G(&b))
}
