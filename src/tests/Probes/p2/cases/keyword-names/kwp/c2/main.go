package main

import (
	"fmt"

	"example.com/probe/lib2"
)

// Another package's unexported method with a keyword's name, promoted through each kind of embed: a pointer adapter answered
// the zero value where the way to the method is an embedded interface.
type (
	genericGate[T any] struct {
		lib2.Gate
		v T
	}
	overValue        struct{ lib2.Holds }
	overPointer      struct{ *lib2.Holds }
	overPointers     struct{ *lib2.HoldsPointer }
	overBelow        struct{ overPointer }
	overBelowPointer struct{ *overPointer }
	overDoor         struct{ lib2.Door }
	overDoorPointer  struct{ *lib2.Door }
	overKnob         struct{ *lib2.Knob }
	overBoth         struct{ *lib2.Both }
	overBeside       struct {
		*lib2.Holds
		lib2.Tag
	}
	overGate  struct{ lib2.Gate }
	overNamed overPointer
)

func main() {
	d := lib2.Door{N: "d"}
	h := &lib2.Holds{Gate: d}
	g, v, p := genericGate[int]{d, 1}, overValue{*h}, overPointer{h}
	pp, b, bp := overPointers{&lib2.HoldsPointer{Holds: h}}, overBelow{p}, overBelowPointer{&p}
	do, dp, k := overDoor{d}, overDoorPointer{&d}, overKnob{&lib2.Knob{N: "k"}}
	bo, bs, di, n := overBoth{&lib2.Both{Gate: d, Mark: lib2.Tag{N: 1}}}, overBeside{h, lib2.Tag{N: 2}}, overGate{&lib2.Knob{N: "q"}}, overNamed(p)

	fmt.Println(lib2.Use(g), "|", lib2.Use(&g))
	fmt.Println(lib2.Use(v), "|", lib2.Use(&v))
	fmt.Println(lib2.Use(p), "|", lib2.Use(&p))
	fmt.Println(lib2.Use(pp), "|", lib2.Use(&pp))
	fmt.Println(lib2.Use(b), "|", lib2.Use(&b))
	fmt.Println(lib2.Use(bp), "|", lib2.Use(&bp))
	fmt.Println(lib2.Use(do), "|", lib2.Use(&do))
	fmt.Println(lib2.Use(dp), "|", lib2.Use(&dp))
	fmt.Println(lib2.Use(k), "|", lib2.Use(&k))
	fmt.Println(lib2.Use(bo), "|", lib2.Use(&bo))
	fmt.Println(lib2.Use(bs), "|", lib2.Use(&bs))
	fmt.Println(lib2.Use(di), "|", lib2.Use(&di))
	fmt.Println(lib2.Use(n), "|", lib2.Use(&n))

	for i, v := range []any{g, &g, v, &v, p, &p, pp, &pp, b, &b, bp, &bp, do, &do, dp, &dp, k, &k, bo, &bo, bs, &bs, di, &di, n, &n} {
		fmt.Println(i, lib2.Ask(v))
	}
}
