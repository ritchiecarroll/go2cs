// Package lib holds two plain generic types, so an alias can nest one inside the other.
package lib

type Box[T any] struct{ Value T }

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}
