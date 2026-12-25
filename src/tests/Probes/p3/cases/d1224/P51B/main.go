// The hidden method reached a shorter way than through the interface field named like the interface.
package main

import (
	"fmt"

	"P51B/far"
	"P51B/lib"
)

// 1: a second interface with the hidden method, embedded directly: Go takes its lock, and Name from the Gate
type shallower struct {
	*lib.Named
	lib.Other
}
type shallowerFar struct {
	*far.Far
	lib.Other
}

// 2: the same through a struct of lib's, at the same depth as the Gate under a type of lib's
type sameDepth struct {
	*far.Far
	lib.HoldsOther
}

// 3: Name from an interface field, lock from a struct of lib's
type mixed struct {
	lib.HoldsNamer
	*lib.Locker
}
type mixedOwnName struct{ *lib.Locker }

func (mixedOwnName) Name() string { return "own" }

func try(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	return f()
}

func main() {
	d := lib.Door{N: "d"}
	h := lib.Holds{Gate: d}
	n := lib.Named(h)
	f := far.Far{Holds: &h}
	a, b := shallower{&n, lib.Key{N: "k"}}, shallowerFar{&f, lib.Key{N: "k"}}
	fmt.Println(1, lib.Ask(a), "|", lib.Ask(&a), "|", lib.Ask(b), "|", lib.Ask(&b))
	c := sameDepth{&f, lib.HoldsOther{Other: lib.Key{N: "k"}}}
	fmt.Println(2, lib.Ask(c), "|", lib.Ask(&c))
	e, g := mixed{lib.HoldsNamer{Namer: d}, &lib.Locker{N: "l"}}, mixedOwnName{&lib.Locker{N: "l"}}
	fmt.Println(3, lib.Ask(e), "|", lib.Ask(&e), "|", lib.Ask(g), "|", lib.Ask(&g))
}
