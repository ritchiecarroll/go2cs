// Package lib holds a named pointer type that another package defines its own type over.
package lib

type T struct {
	N int
}

// P is the named pointer the parent's `type B lib.P` names through a selector.
type P *T

// New returns a P over a fresh T.
func New(n int) P {
	return &T{N: n}
}
