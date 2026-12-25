// Package util holds generics with no method constraint that lib hands its type parameter to.
package util

import "fmt"

func Zero[T any]() T { var z T; return z }

func TypeOf[T any](x T) string { return fmt.Sprintf("%T", x) }

func Same[T comparable](a, b T) bool { return a == b }

func Ident[T any](x T) T { return x }

func Index[T comparable](xs []T, x T) int {
	for i, v := range xs {
		if v == x {
			return i
		}
	}
	return -1
}
