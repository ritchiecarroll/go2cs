// The interface asked for is one of main's that embeds lib's.
package main

import (
	"fmt"

	"P52B/lib"
)

type myGate interface {
	lib.Gate
	Extra() string
}
type onlyGate interface{ lib.Gate }
type extra struct{}

func (extra) Extra() string { return "extra" }

type withHolds struct {
	*lib.Holds
	extra
}
type withNamed struct {
	*lib.Named
	extra
}
type withValue struct {
	lib.Holds
	extra
}
type plain struct{ *lib.Holds }

func useMine(g myGate) string   { return lib.Use(g) + " " + g.Extra() }
func useOnly(g onlyGate) string { return lib.Use(g) }

func main() {
	d := lib.Door{N: "d"}
	h := lib.Holds{Gate: d}
	n := lib.Named(h)
	a, b, c, p := withHolds{&h, extra{}}, withNamed{&n, extra{}}, withValue{h, extra{}}, plain{&h}
	fmt.Println(1, useMine(a), "|", useMine(&a))
	fmt.Println(2, useMine(b), "|", useMine(&b))
	fmt.Println(3, useMine(c), "|", useMine(&c))
	fmt.Println(4, useOnly(p), "|", useOnly(&p), "|", useOnly(a), "|", useOnly(&a))
}
