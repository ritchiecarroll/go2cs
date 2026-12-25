package main

import (
	"fmt"

	"example.com/probe/lib"
)

type a1 struct{ lib.NamedBig }
type a2 struct{ *lib.NamedBig }
type a3 struct{ lib.HoldsBig }
type a4 struct{ a1 }
type a5 struct{ *a2 }
type ownBig lib.HoldsBig
type a6 struct{ ownBig }

type extra struct{ n int }

func (extra) Extra() string { return "x" }

type onlyGate interface{ lib.Gate }
type b1 struct {
	*lib.Holds
	extra
}
type b2 struct {
	lib.Holds
	extra
}
type b3 struct {
	extra
	b1
}
type b4 struct {
	onlyGate
	extra
}
type wide interface {
	lib.Gate
	Extra() string
}

type c1 struct {
	lib.HoldsLocker
	lib.HoldsNamer
}
type c2 struct {
	*lib.HoldsLocker
	*lib.HoldsNamer
}
type c3 struct {
	lib.Locker
	lib.Namer
}
type c4 struct {
	lib.HoldsMore
	lib.HoldsNamer
}
type c5 struct {
	lib.DefLocker
	lib.HoldsNamer
}
type c6 struct{ c1 }
type c8 struct {
	lib.Locked
	lib.HoldsNamer
}
type c9 struct {
	lib.Locker
	extra
}

func (c9) Name() string { return "own" }

func useOnly(g onlyGate) string { return lib.Use(g) }
func useWide(g wide) string     { return lib.Use(g) + g.Extra() }

func show(name string, g lib.Gate) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic", r)
		}
	}()
	var x any = g
	_, ok := x.(onlyGate)
	fmt.Println(name, lib.Use(g), useOnly(g), ok)
}

func main() {
	d := lib.Door{N: "d"}
	k := lib.Key{}
	nb := lib.NamedBig{Big: d}
	v1, v2, v3 := a1{nb}, a2{&nb}, a3{lib.HoldsBig{Big: d}}
	show("a1", v1)
	show("a1p", &v1)
	show("a2", v2)
	show("a2p", &v2)
	show("a3", v3)
	show("a3p", &v3)
	v4, v5, v6 := a4{v1}, a5{&v2}, a6{ownBig{Big: d}}
	show("a4", v4)
	show("a4p", &v4)
	show("a5", v5)
	show("a5p", &v5)
	show("a6", v6)
	show("a6p", &v6)
	show("nb", nb)
	show("nbp", &nb)
	w1, w2 := b1{&lib.Holds{Gate: d}, extra{}}, b2{lib.Holds{Gate: d}, extra{}}
	fmt.Println(useOnly(w1), useOnly(&w1), useWide(w1), useWide(&w1))
	fmt.Println(useOnly(w2), useOnly(&w2), useWide(w2), useWide(&w2))
	show("b1p", &w1)
	w3, w4 := b3{extra{}, w1}, b4{d, extra{}}
	show("b3", w3)
	show("b3p", &w3)
	show("b4", w4)
	show("b4p", &w4)
	fmt.Println(useWide(w4), useWide(&w4))
	x1 := c1{lib.HoldsLocker{Locker: k}, lib.HoldsNamer{Namer: d}}
	x2 := c2{&lib.HoldsLocker{Locker: k}, &lib.HoldsNamer{Namer: d}}
	x3, x4 := c3{k, d}, c4{lib.HoldsMore{HoldsLocker: x1.HoldsLocker}, x1.HoldsNamer}
	x5, x6 := c5{lib.DefLocker{Locker: k}, x1.HoldsNamer}, c6{x1}
	x8, x9 := c8{lib.Locked{}, x1.HoldsNamer}, c9{k, extra{}}
	show("c1", x1)
	show("c1p", &x1)
	show("c2", x2)
	show("c2p", &x2)
	show("c3", x3)
	show("c3p", &x3)
	show("c4", x4)
	show("c4p", &x4)
	show("c5", x5)
	show("c5p", &x5)
	show("c6", x6)
	show("c6p", &x6)
	show("c8", x8)
	show("c8p", &x8)
	show("c9", x9)
	show("c9p", &x9)
}
