// Package lib holds generic types with no shape witness and the generic interfaces they implement.
package lib

type Getter[T any] interface{ Get() T }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

// Valuer takes the SECOND of Pair's type parameters.
type Valuer[V any] interface{ Value() V }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) Value() V { return p.Val }
