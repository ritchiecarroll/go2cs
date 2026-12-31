// Package util has a generic that lib calls, with no constraint on its type parameter.
package util

func Zero[T any]() T {
	var z T
	return z
}
