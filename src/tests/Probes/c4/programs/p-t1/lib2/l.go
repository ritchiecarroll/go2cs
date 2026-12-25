package lib2

import "t1/lib"

// Over holds lib's tie one level further down.
type Over struct{ lib.Tie3 }

type e struct{ s string }

func (e) Decode() string { return "e" }

// Mix ties lib's method with one of its own.
type Mix struct {
	lib.One
	e
}
