// Package lib declares generic aliases that another package converts to.
package lib

type Box[T any] struct {
	V    T
	List []T
}

func (b Box[T]) Get() T { return b.V }

type Seq[T any] func(func(T) bool)

type (
	Keyed[K comparable] = map[K]string
	Boxed[T any]        = Box[T]
	Hook[T any]         = func(T) (T, error)
)
