// Package low declares the constraint and generics over it, as libopenapi's datamodel/low does.
package low

import "errors"

type Buildable[T any] interface {
	Build(s string) error
	Name() string
	*T
}

type Reference[T any] struct {
	Value T
	Key   string
}

var ErrEmpty = errors.New("empty")

// Extract is a generic of the constraint's own package.
func Extract[T Buildable[N], N any](key string) (Reference[T], error) {
	var n T = new(N)
	if err := n.Build(key); err != nil {
		return Reference[T]{}, err
	}
	return Reference[T]{Value: n, Key: key}, nil
}

// Named is what a Buildable is as a value.
type Named interface{ Name() string }
