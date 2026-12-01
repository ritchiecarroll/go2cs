package main

import (
	"fmt"
	"strings"
)

type Joiner[T fmt.Stringer] struct{ sep string }

func (j Joiner[T]) Join(xs ...T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = x.String()
	}
	return strings.Join(parts, j.sep)
}

type Color int

func (c Color) String() string { return [...]string{"red", "green", "blue"}[c] }

func Append[T any](dst []T, xs ...T) []T { return append(dst, xs...) }

func main() {
	j := Joiner[Color]{"+"}
	fmt.Println(j.Join(0, 2, 1), j.Join())
	cs := []Color{2, 2}
	fmt.Println(j.Join(cs...))
	base := make([]int, 2, 10)
	a := Append(base, 1, 2)
	b := Append(base, 9)
	fmt.Println(a, b, len(base))
	fmt.Println(Append[any](nil, 1, "x", nil))
}
