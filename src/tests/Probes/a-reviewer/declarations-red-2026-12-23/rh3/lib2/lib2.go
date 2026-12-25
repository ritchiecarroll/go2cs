// Package lib2 has structs that promote a method through a generic struct.
package lib2

type P struct{}

func (P) First() string { return "first" }

type alias = P

type gen[T any] struct{ val T }

func (g gen[T]) First() string { return "gen first" }

type G[T any] struct {
	alias
	val T
}

type H[T any] struct {
	P
	val T
}

type K[T any] struct{ val T }

func (k K[T]) First() string { return "K first" }

type X1 struct{ G[int] }    // an unexported alias of an exported struct, below a generic struct
type X6 struct{ *gen[int] } // a pointer to an unexported generic struct
type X7 struct{ H[int] }    // an exported struct below a generic struct
type X8 struct{ K[int] }    // a generic struct with the method itself
