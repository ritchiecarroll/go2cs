// Package lib instantiates its own generics at no second choice: only its importers do.
package lib

import "fmt"

type Marker[U any] interface{ Name() string }

type Box[E any] struct{ V E }

func (b Box[E]) Name() string { return fmt.Sprintf("box %v", b.V) }

func NameOf[T Marker[U], U any](t T, u U) string { return t.Name() + fmt.Sprintf(" %T", u) }

type Holder[T Marker[U], U any] struct {
	T T
	U U
}

func (h Holder[T, U]) Say() string                   { return h.T.Name() + "!" }
func New[T Marker[U], U any](t T, u U) *Holder[T, U] { return &Holder[T, U]{t, u} }
