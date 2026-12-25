package main

import (
	"fmt"

	"PromotedThroughExportedForeignEmbed/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

type Gn[T any] struct{ X }

// A3: a generic embed of this package one level below the foreign struct; Go calls X's (depth 2).
type A3 struct {
	lib.Handle
	Gn[int]
}

type XA = X

type L6 struct{ XA }

// A6: an alias embed; Go calls X's (depth 2).
type A6 struct {
	lib.Handle
	L6
}

type Mid9 struct{ lib.Handle }

// A9: the foreign struct one level down, a generic embed beside it; Go calls X's (depth 2 against 4).
type A9 struct {
	Mid9
	Gn[int]
}

type M10 struct{ N10 }
type N10 struct{ Gn[int] }

// A10: X four deep, Handle's three; Go calls Handle's.
type A10 struct {
	lib.Handle
	M10
}

func show(d lib.Decoder) string { return d.Decode() }

func main() {
	a3 := A3{lib.NewHandle("h3"), Gn[int]{}}
	fmt.Println(a3.Decode(), show(a3), show(&a3))
	a6 := A6{lib.NewHandle("h6"), L6{}}
	fmt.Println(a6.Decode(), show(a6), show(&a6))
	a9 := A9{Mid9{lib.NewHandle("h9")}, Gn[int]{}}
	fmt.Println(a9.Decode(), show(a9), show(&a9))
	a10 := A10{lib.NewHandle("h10"), M10{}}
	fmt.Println(a10.Decode(), show(a10), show(&a10))
}
