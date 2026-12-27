package main

import (
	"fmt"
	"strings"

	"PromotedForeignDepth/lib"
)

// A struct embeds two pointers and a struct of another package by value, and Go promotes Decode from inside one of the
// pointers, whose type promotes it itself: go2cs-gen listed only the methods that the pointers' types declare, so the
// implementation called Decode on the value embed, which has none (CS1501), or on another that has a deeper one.

type naming struct{ n int }

func (n *naming) Label() string { return "naming" }

type holdsDirect struct{ lib.Direct }
type holdsHolder struct{ holdsDirect }
type holdsPointer struct{ *lib.Other }

type pointersFirst struct {
	*naming
	*holdsDirect
	strings.Reader
}
type valueFirst struct {
	strings.Reader
	*holdsDirect
	*naming
}
type deeperPointer struct {
	*naming
	strings.Reader
	*holdsHolder
}
type throughPointer struct {
	*holdsPointer
	strings.Reader
	*naming
}
type nearerValue struct {
	*holdsHolder
	lib.Direct
	*naming
}
type nearerPointer struct {
	*holdsDirect
	lib.Near
	*naming
}
type bothPointers struct {
	*holdsHolder
	*holdsPointer
	strings.Reader
}

func twoPointers() {
	direct := &holdsDirect{}
	holder := &holdsHolder{}
	pointer := &holdsPointer{&lib.Other{}}
	n := &naming{}
	a, b := pointersFirst{naming: n, holdsDirect: direct}, valueFirst{naming: n, holdsDirect: direct}
	c, d := deeperPointer{naming: n, holdsHolder: holder}, throughPointer{naming: n, holdsPointer: pointer}
	e, f := nearerValue{naming: n, holdsHolder: holder}, nearerPointer{naming: n, holdsDirect: direct}
	g := bothPointers{holdsHolder: holder, holdsPointer: pointer}

	for _, v := range []lib.Decoder{a, &a, b, &b, c, &c, d, &d, e, &e, f, &f, g, &g} {
		fmt.Printf("%T %s\n", v, v.Decode())
	}

	fmt.Println(a.Decode(), b.Decode(), c.Decode(), d.Decode(), e.Decode(), f.Decode(), g.Decode())

	for _, v := range []any{a, &b, c, &d, e, &f, g} {
		_, decodes := v.(lib.Decoder)
		l, labels := v.(interface{ Label() string })
		fmt.Print(decodes, labels, " ")
		if labels {
			fmt.Print(l.Label(), " ")
		}
	}
	fmt.Println()
}
