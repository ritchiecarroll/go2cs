package main

import (
	"fmt"

	"example.com/probe/far"
	"example.com/probe/lib"
)

type overNamedValue struct{ lib.Named }
type overFarValue struct{ far.FarValue }
type overFarNamed struct{ far.FarNamed }
type overFarther struct{ *far.Farther }
type overFarDefined struct{ *far.FarDefined }
type overGeneric struct{ *lib.NamedGen[int] }
type twice struct{ *overFarther }

func main() {
	h := lib.Holds{Gate: lib.Door{N: "d"}}
	n := lib.Named(h)
	f := far.Far{Holds: &h}
	fd := far.FarDefined(f)
	a := overNamedValue{n}
	b := overFarValue{far.FarValue{Holds: h}}
	c := overFarNamed{far.FarNamed{Named: &n}}
	d := overFarther{&far.Farther{Far: &f}}
	e := overFarDefined{&fd}
	g := overGeneric{&lib.NamedGen[int]{Gate: h.Gate, V: 1}}
	t := twice{&d}
	fmt.Println(lib.Use(a), "|", lib.Use(&a), "|", lib.Is(a), "|", lib.Is(&a))
	fmt.Println(lib.Use(b), "|", lib.Use(&b), "|", lib.Is(b), "|", lib.Is(&b))
	fmt.Println(lib.Use(c), "|", lib.Use(&c), "|", lib.Is(c), "|", lib.Is(&c))
	fmt.Println(lib.Use(d), "|", lib.Use(&d), "|", lib.Is(d), "|", lib.Is(&d))
	fmt.Println(lib.Use(e), "|", lib.Use(&e), "|", lib.Is(e), "|", lib.Is(&e))
	fmt.Println(lib.Use(g), "|", lib.Use(&g), "|", lib.Is(g), "|", lib.Is(&g))
	fmt.Println(lib.Use(t), "|", lib.Use(&t), "|", lib.Is(t), "|", lib.Is(&t))
}
