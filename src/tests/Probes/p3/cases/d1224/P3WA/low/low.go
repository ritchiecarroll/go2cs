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

type Named interface{ Name() string }

// Keep stores T and calls no method.
func Keep[T Buildable[N], N any](v T) Reference[T] { return Reference[T]{Value: v, Key: "kept"} }

// Extract calls a method.
func Extract[T Buildable[N], N any](key string) (Reference[T], error) {
	var n T = new(N)
	if err := n.Build(key); err != nil {
		return Reference[T]{}, err
	}
	return Reference[T]{Value: n, Key: key}, nil
}
