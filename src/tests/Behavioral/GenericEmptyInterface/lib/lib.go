// Package lib declares a generic type over the empty interface for another package to use.
package lib

type Value[T any] interface{}

type Holder[T any] struct{ V Value[T] }

func Wrap[T any](v T) Value[T] { return v }
