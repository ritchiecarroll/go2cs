package main

import (
	"fmt"

	"go2cs/DynamicInterfaceKeywordMethod/lib"
)

// Another package's unexported method with a keyword's name, promoted through each kind of embed: a pointer adapter answered
// the zero value where the way to the method is an embedded interface.
type (
	genericGate[T any] struct {
		lib.Gate
		v T
	}
	overValue        struct{ lib.Holds }
	overPointer      struct{ *lib.Holds }
	overPointers     struct{ *lib.HoldsPointer }
	overBelow        struct{ overPointer }
	overBelowPointer struct{ *overPointer }
	overDoor         struct{ lib.Door }
	overDoorPointer  struct{ *lib.Door }
	overKnob         struct{ *lib.Knob }
	overBoth         struct{ *lib.Both }
	overBeside       struct {
		*lib.Holds
		lib.Tag
	}
	overGate  struct{ lib.Gate }
	overNamed overPointer
)

func behindPointers() {
	d := lib.Door{N: "d"}
	h := &lib.Holds{Gate: d}
	g, v, p := genericGate[int]{d, 1}, overValue{*h}, overPointer{h}
	pp, b, bp := overPointers{&lib.HoldsPointer{Holds: h}}, overBelow{p}, overBelowPointer{&p}
	do, dp, k := overDoor{d}, overDoorPointer{&d}, overKnob{&lib.Knob{N: "k"}}
	bo, bs, di, n := overBoth{&lib.Both{Gate: d, Mark: lib.Tag{N: 1}}}, overBeside{h, lib.Tag{N: 2}}, overGate{&lib.Knob{N: "q"}}, overNamed(p)

	fmt.Println(lib.Use(g), "|", lib.Use(&g))
	fmt.Println(lib.Use(v), "|", lib.Use(&v))
	fmt.Println(lib.Use(p), "|", lib.Use(&p))
	fmt.Println(lib.Use(pp), "|", lib.Use(&pp))
	fmt.Println(lib.Use(b), "|", lib.Use(&b))
	fmt.Println(lib.Use(bp), "|", lib.Use(&bp))
	fmt.Println(lib.Use(do), "|", lib.Use(&do))
	fmt.Println(lib.Use(dp), "|", lib.Use(&dp))
	fmt.Println(lib.Use(k), "|", lib.Use(&k))
	fmt.Println(lib.Use(bo), "|", lib.Use(&bo))
	fmt.Println(lib.Use(bs), "|", lib.Use(&bs))
	fmt.Println(lib.Use(di), "|", lib.Use(&di))
	fmt.Println(lib.Use(n), "|", lib.Use(&n))

	for i, v := range []any{g, &g, v, &v, p, &p, pp, &pp, b, &b, bp, &bp, do, &do, dp, &dp, k, &k, bo, &bo, bs, &bs, di, &di, n, &n} {
		fmt.Println(i, lib.Ask(v))
	}

	behindFar(h)
}
