package main

import (
	"fmt"

	"g13/lib"
)

type own struct{}

func (own) Decode() string { return "own" }

type own2 struct{}

func (own2) Decode() string { return "own2" }

type tieOwn struct {
	own
	own2
}
type other struct{ n int }

type A struct {
	*lib.V
	tieOwn
	*lib.BelowV
}
type B struct {
	*lib.BelowV
	*lib.V
	other
}
type C struct {
	*lib.P
	*lib.BelowV
	tieOwn
}
type D struct {
	*lib.BelowP
	*lib.V
}
type E struct {
	*lib.BelowPV
	other
	*lib.P
}

// Three pointers, and the one Go selects is the last.
type F struct {
	*lib.BelowV
	*lib.BelowP
	*lib.V
	tieOwn
}

// Two as deep tie, so none.
type G struct {
	*lib.V
	*lib.P
	tieOwn
}

func show(name string, v, p any) {
	_, open := v.(lib.Open)
	fmt.Println(name, lib.Try(v), lib.Try(p), open)
}

func main() {
	v, p := &lib.V{}, &lib.P{}
	bv, bp, bpv := &lib.BelowV{}, &lib.BelowP{}, &lib.BelowPV{V: v}
	show("A", A{V: v, BelowV: bv}, &A{V: v, BelowV: bv})
	show("B", B{V: v, BelowV: bv}, &B{V: v, BelowV: bv})
	show("C", C{P: p, BelowV: bv}, &C{P: p, BelowV: bv})
	show("D", D{V: v, BelowP: bp}, &D{V: v, BelowP: bp})
	show("E", E{P: p, BelowPV: bpv}, &E{P: p, BelowPV: bpv})
	show("F", F{V: v, BelowV: bv, BelowP: bp}, &F{V: v, BelowV: bv, BelowP: bp})
	show("G", G{V: v, P: p}, &G{V: v, P: p})
	fmt.Println(p.N)
}
