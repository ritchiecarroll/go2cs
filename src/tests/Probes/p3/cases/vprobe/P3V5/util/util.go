// Package util holds generics with no method constraint whose bodies make containers of the type parameter.
package util

import "fmt"

func Collect[T any](xs ...T) []T {
	out := make([]T, len(xs)+1)
	copy(out, xs)
	return out
}

func Index[T comparable](xs ...T) map[T]int {
	m := make(map[T]int)
	for i, x := range xs {
		m[x] = i
	}
	return m
}

func Describe[T any](x T) string { return fmt.Sprintf("%T %v", []T{x}, x) }

func Queue[T any](x T) T {
	c := make(chan T, 1)
	c <- x
	return <-c
}
