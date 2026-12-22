// Package other holds a function and a generic function another package takes as values.
package other

func Open() string { return "other" }

func Same[T any](x T) T { return x }

// Taken takes the values here.
func Taken() (func() string, func(int) int) { return Open, Same[int] }
