// Package lib3 is the third package on the way: a generic struct with a method, and structs over it.
package lib3

type G[X any] struct{ val X }

func (g G[X]) Pair() string { return "G.Pair" }

type P struct{}

func (P) Plain() string { return "P.Plain" }

type B3 struct{ G[string] } // embeds the generic struct itself

type C3 struct{ B3 } // one more level, same package

type GQ[X any] struct { // a generic struct over a plain one
	P
	val X
}

type AliasG = G[int]
