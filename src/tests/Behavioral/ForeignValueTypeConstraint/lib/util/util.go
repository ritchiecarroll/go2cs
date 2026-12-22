// Package util is imported by lib alone.
package util

func Same[T comparable](a, b T) bool { return a == b }

func Ident[T any](v T) T { return v }

func Size[T any](v T) uintptr { return size(v) }
