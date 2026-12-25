// Package vallib declares a generic struct with value receivers whose methods do not name the type
// parameter, and a non-generic interface every instantiation satisfies.
package vallib

import "fmt"

type Sized interface {
	Len() int
	Describe() string
}

type Bag[T any] struct{ Items []T }

func (b Bag[T]) Len() int { return len(b.Items) }

func (b Bag[T]) Describe() string { return fmt.Sprint(b.Items) }
