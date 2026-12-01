package main

import (
	"fmt"
	"strings"
)

func Join[T any](sep string, xs ...T) string {
	var parts []string
	for _, x := range xs {
		parts = append(parts, fmt.Sprint(x))
	}
	return strings.Join(parts, sep)
}

func Append[T any](s []T, vs ...T) []T { return append(s, vs...) }

func Count[T any](xs ...T) int { return len(xs) }

func main() {
	s := []int{1, 2, 3}
	fmt.Println(Join(",", s...), Join[string]("-"), Join("+", "a", "b"))
	a := Append(s[:1], 9, 8)
	fmt.Println(a, s)
	var none []float64
	fmt.Println(Count(none...), Count[int](), Count(1, 2), Count[any](nil), Count[any](nil...))
}
