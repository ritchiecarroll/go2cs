// Package dep has a generic array type another package defines its own over.
package dep

type Vec[T any] [3]T

func (v Vec[T]) First() T { return v[0] }

func Same[T comparable](v Vec[T], u [3]T) bool { return v == u }
