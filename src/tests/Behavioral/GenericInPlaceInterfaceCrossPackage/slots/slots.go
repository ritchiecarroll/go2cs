// Package slots writes interfaces in place over type parameters, for another package to fill.
package slots

type Held[T any] struct {
	Src interface{ Get() T }
}

type Table[K comparable, V any] struct {
	Src interface {
		Lookup(key K) (V, bool)
	}
}

func Read[T any](s interface{ Get() T }) T { return s.Get() }

func Wrap[T any](s interface{ Get() T }) Held[T] { return Held[T]{Src: s} }
