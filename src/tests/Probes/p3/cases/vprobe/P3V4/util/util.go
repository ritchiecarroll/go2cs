// Package util holds generics with no method constraint that lib hands its type parameter to.
package util

import "fmt"

func Same[T comparable](a, b T) bool { return a == b }

func Ident[T any](x T) T { return x }

func TypeOf[T any](x T) string { return fmt.Sprintf("%T", x) }
