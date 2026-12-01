package main

import (
	"errors"
	"fmt"
)

type NotFound[T any] struct{ Key T }

func (e NotFound[T]) Error() string { return fmt.Sprintf("not found: %v", e.Key) }

func Find[K comparable, V any](m map[K]V, k K) (V, error) {
	v, ok := m[k]
	if !ok {
		return v, fmt.Errorf("find: %w", NotFound[K]{k})
	}
	return v, nil
}

func main() {
	_, err := Find(map[string]int{"a": 1}, "b")
	fmt.Println(err)
	var nf NotFound[string]
	fmt.Println(errors.As(err, &nf), nf.Key)
	var ni NotFound[int]
	fmt.Println(errors.As(err, &ni))
	v, err := Find(map[int]string{1: "x"}, 1)
	fmt.Println(v, err)
}
