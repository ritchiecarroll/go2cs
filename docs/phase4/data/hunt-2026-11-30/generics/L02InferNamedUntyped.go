package main

import (
	"cmp"
	"fmt"
)

type ID int
type Celsius float64

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Sum[T ~int | ~float64](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func main() {
	fmt.Printf("%T %v\n", Max(ID(1), 2), Max(ID(1), 2))
	fmt.Printf("%T %v\n", Max(5, ID(1)), Max(5, ID(1)))
	fmt.Printf("%T %v\n", Sum([]Celsius{1.5, 2}), Sum([]Celsius{1.5, 2}))
	fmt.Printf("%T %v\n", Max(1.0, 2), Max(1.0, 2))
}
