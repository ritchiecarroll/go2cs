// Package util is imported by lib alone.
package util

import "fmt"

func Show[T fmt.Stringer](v T) string { return "<" + v.String() + ">" }
