// Wider forms beside the empty answer through a pointer: what else the struct has beside the way to the interface.
package main

import (
	"fmt"

	"P51A/far"
	"P51A/lib"
)

// 1: a field of main's named like the interface field, of another type
type fieldGate struct {
	*lib.Named
	Gate int
}
type fieldGateFar struct {
	*far.Far
	Gate string
}

// 2: a method of main's named like the interface field
type methodGate struct{ *lib.Named }

func (methodGate) Gate() int { return 7 }

// 3: the struct's own exported method beside lib's hidden one
type ownName struct{ *lib.Named }

func (ownName) Name() string { return "own" }

type ownNamePtr struct{ *far.Far }

func (*ownNamePtr) Name() string { return "own-ptr" }

// 4: the exported method from another embed, one level down
type namer struct{}

func (namer) Name() string { return "namer" }

type twoWays struct {
	*lib.Named
	namer
}

// 5: a second, deeper way to an interface field of the same name
type deeper struct{ far.Deep }
type twoDepths struct {
	*lib.Named
	deeper
}

// 6: a nil pointer on the way
type nilWay struct{ *far.Far }

// 7: the hidden method from an interface the interface embeds
type wide struct{ *lib.NamedWide }
type wideOwn struct{ *lib.NamedWide }

func (wideOwn) Name() string { return "wide-own" }

// 8: a type of main's named like the interface
type Gate int
type besideType struct{ *lib.Named }

// 9: generic structs
type gen[T any] struct {
	*lib.Named
	v T
}
type genFar[T any] struct {
	*far.Far
	Gate T
}

// 10: struct over struct of main's
type inner struct{ *lib.Named }
type outer struct{ inner }
type outerPtr struct{ *inner }

func try(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	return f()
}

func main() {
	d1, d2 := lib.Door{N: "d"}, lib.Door{N: "e"}
	h, h2 := lib.Holds{Gate: d1}, lib.Holds{Gate: d2}
	n := lib.Named(h)
	f := far.Far{Holds: &h}
	a, b := fieldGate{&n, 1}, fieldGateFar{&f, "g"}
	fmt.Println(1, lib.Use(a), "|", lib.Use(&a), "|", lib.Use(b), "|", lib.Use(&b), "|", a.Gate, b.Gate)
	c := methodGate{&n}
	fmt.Println(2, lib.Use(c), "|", lib.Use(&c), "|", c.Gate())
	e, g := ownName{&n}, ownNamePtr{&f}
	fmt.Println(3, lib.Use(e), "|", lib.Use(&e), "|", lib.Use(&g), "|", lib.Ask(g), "|", lib.Ask(&g))
	i := twoWays{&n, namer{}}
	fmt.Println(4, lib.Use(i), "|", lib.Use(&i), "|", lib.Ask(i), "|", lib.Ask(&i))
	j := twoDepths{&n, deeper{far.Deep{Far: far.Far{Holds: &h2}}}}
	fmt.Println(5, lib.Use(j), "|", lib.Use(&j), "|", lib.Use(j.deeper), "|", lib.Use(&j.deeper))
	k := nilWay{}
	fmt.Println(6, try(func() string { return lib.Use(k) }), "|", try(func() string { return lib.Use(&k) }), "|", try(func() string { return lib.Ask(&k) }))
	nw := lib.NamedWide(lib.HoldsWide{Wide: d1})
	l, m := wide{&nw}, wideOwn{&nw}
	fmt.Println(7, lib.UseWide(l), "|", lib.UseWide(&l), "|", lib.UseWide(m), "|", lib.UseWide(&m))
	o := besideType{&n}
	fmt.Println(8, lib.Use(o), "|", lib.Use(&o), "|", Gate(3))
	p, q := gen[int]{&n, 7}, genFar[string]{&f, "t"}
	fmt.Println(9, lib.Use(p), "|", lib.Use(&p), "|", lib.Use(q), "|", lib.Use(&q), "|", p.v, q.Gate)
	in := inner{&n}
	r, s := outer{in}, outerPtr{&in}
	fmt.Println(10, lib.Use(r), "|", lib.Use(&r), "|", lib.Use(s), "|", lib.Use(&s), "|", lib.Ask(&r), "|", lib.Ask(&s))
}
