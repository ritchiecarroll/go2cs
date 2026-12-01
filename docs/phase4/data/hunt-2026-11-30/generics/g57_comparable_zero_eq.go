package main

import "fmt"

func IsZero[T comparable](v T) bool {
	var zero T
	return v == zero
}

func IndexOf[T comparable](xs []T, v T) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}

type key struct {
	a string
	b int
}

func main() {
	var e error
	var p *int
	fmt.Println(IsZero(0), IsZero(""), IsZero(key{}), IsZero(key{"a", 0}), IsZero(p), IsZero(e))
	fmt.Println(IsZero[any](nil), IsZero[any](0), IsZero(3.0), IsZero([2]int{}), IsZero([2]int{0, 1}))
	fmt.Println(IndexOf([]key{{"x", 1}, {"y", 2}}, key{"y", 2}), IndexOf([]any{1, "a", 2.5}, any("a")), IndexOf([]string{}, "q"))
	var i1, i2 any = key{"a", 1}, key{"a", 1}
	fmt.Println(IndexOf([]any{i1}, i2))
}
