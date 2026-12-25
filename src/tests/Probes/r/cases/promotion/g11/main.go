package main

import (
	"fmt"

	"g11/lib"
)

type own struct{}

func (own) Decode() string { return "own" }

type own2 struct{}

func (own2) Decode() string { return "own2" }

// Two Decodes one level down in each, so none.
type tieMixed struct {
	*lib.W
	own
}
type tieOwn struct {
	own
	own2
}
type tieLib struct {
	lib.W
	lib.V
}

type A struct {
	*lib.V
	tieMixed
}
type B struct {
	lib.V
	tieOwn
}
type C struct {
	tieLib
	lib.V
}
type D struct {
	lib.V
	tieMixed
}
type E struct {
	tieMixed
	lib.V
	n int
}
type F struct {
	belowTie
	*lib.V
}
type belowTie struct{ tieOwn }

func show(name string, v, p any) { fmt.Println(name, lib.Try(v), lib.Try(p)) }

func main() {
	show("A", A{V: &lib.V{}}, &A{V: &lib.V{}})
	show("B", B{}, &B{})
	show("C", C{}, &C{})
	show("D", D{}, &D{})
	show("E", E{}, &E{})
	show("F", F{V: &lib.V{}}, &F{V: &lib.V{}})
}
