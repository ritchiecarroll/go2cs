// More forms beside row 500: the hidden method from an unnamed-to-main interface, types of main defined over lib's
// structs, a field main cannot name, and my own lock beside lib's.
package main

import (
	"fmt"

	"P50B/far"
	"P50B/lib"
)

// 1: the hidden method is declared by an interface main cannot name
type s1 struct{ lib.HoldsSealed }
type s2 struct{ *lib.HoldsSealed }
type s3 struct{ far.FarSealed }

// 2: main's types defined over lib's and far's structs
type mine lib.Holds
type mineFar far.Far
type overMine struct{ *mine }

// 3: through a field main cannot name
type w1 struct{ lib.Wrapped }
type w2 struct{ *lib.Wrapped }

// 4: main's own lock beside lib's, on the type and below it
type locker struct{ n string }

func (l locker) lock() string { return l.n + ".mine" }

type beside struct {
	lib.Holds
	locker
}
type own struct{ *lib.Holds }

func (o own) lock() string { return "own" }

type mainLock interface{ lock() string }

func askMine(v any) string {
	if l, ok := v.(mainLock); ok {
		return l.lock()
	}
	return "no"
}

func main() {
	d := lib.Door{N: "d"}
	h := lib.Holds{Gate: d}
	hs := lib.HoldsSealed{Sealed: d}
	a, b, c := s1{hs}, s2{&hs}, s3{far.FarSealed{HoldsSealed: hs}}
	fmt.Println(1, lib.AskSealed(a), "|", lib.AskSealed(&a), "|", lib.AskSealed(b), "|", lib.AskSealed(&b), "|", lib.AskSealed(c), "|", lib.AskSealed(&c))
	m, mf := mine(h), mineFar(far.Far{Holds: &h})
	om := overMine{&m}
	fmt.Println(2, lib.Use(m), "|", lib.Use(&m), "|", lib.Use(mf), "|", lib.Use(&mf), "|", lib.Use(om), "|", lib.Use(&om))
	w := lib.Wrap("w")
	x, y := w1{w}, w2{&w}
	fmt.Println(3, lib.Use(x), "|", lib.Use(&x), "|", lib.Use(y), "|", lib.Use(&y), "|", lib.Ask(w), lib.Ask(&w))
	e, f := beside{h, locker{"l"}}, own{&h}
	fmt.Println(4, lib.Ask(e), askMine(e), "|", lib.Ask(&e), askMine(&e), "|", lib.Ask(f), askMine(f), "|", lib.Ask(&f), askMine(&f), "|", e.lock(), f.lock())
}
