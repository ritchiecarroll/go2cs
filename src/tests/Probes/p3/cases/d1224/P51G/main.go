// The interface asked for is not the interface the struct embeds below.
package main

import (
	"fmt"

	"P51G/far"
	"P51G/lib"
)

// 1: the embed is a wider interface of lib's; asked as the narrow one and as the wide one
type overBig struct{ *lib.NamedBig }
type overFarBig struct{ *far.FarBig }

// 2: an interface of main's over lib's
type myGate interface {
	lib.Gate
	Extra() string
}
type extra struct{}

func (extra) Extra() string { return "extra" }

type withExtra struct {
	*lib.Named
	extra
}

func useMine(g myGate) string { return g.Name() + " " + lib.Use(g) + " " + g.Extra() }

// 3: the hidden method from one interface field and Name from another
type split struct {
	*lib.NamedLocker
	lib.HoldsNamer
}
type splitFar struct {
	*far.FarLocker
	lib.HoldsNamer
}

func main() {
	d := lib.Door{N: "d"}
	hb := lib.HoldsBig{Big: d}
	nb := lib.NamedBig(hb)
	a, b := overBig{&nb}, overFarBig{&far.FarBig{HoldsBig: &hb}}
	fmt.Println(1, lib.Ask(a), "|", lib.Ask(&a), "|", lib.AskBig(a), "|", lib.AskBig(&a), "|", lib.Ask(b), "|", lib.Ask(&b), "|", lib.AskBig(b), "|", lib.AskBig(&b))
	n := lib.Named(lib.Holds{Gate: d})
	c := withExtra{&n, extra{}}
	fmt.Println(2, useMine(c), "|", useMine(&c))
	hl := lib.HoldsLocker{Locker: lib.Key{N: "k"}}
	nl := lib.NamedLocker(hl)
	e, f := split{&nl, lib.HoldsNamer{Namer: d}}, splitFar{&far.FarLocker{HoldsLocker: &hl}, lib.HoldsNamer{Namer: d}}
	fmt.Println(3, lib.Ask(e), "|", lib.Ask(&e), "|", lib.Ask(f), "|", lib.Ask(&f))
}
