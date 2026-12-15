package main

import (
	"fmt"
	"slices"
)

var calls int

func isComparable[T comparable]() { calls++ }

func pair[K comparable, V any](k K, v V) string { return fmt.Sprint(k, "=", v) }

func plain() {}

// check is the client-go shape (cache_go118.go): a blank assignment that
// instantiates a generic function only to have the compiler check K.
func check[K comparable]() string {
	_ = isComparable[K]
	_ = pair[K, int]
	return fmt.Sprintf("%T", *new(K))
}

func main() {
	_ = isComparable[int]
	_ = pair[string, bool]
	_, _ = plain, isComparable[string]
	_ = slices.Index[[]int, int]
	fmt.Println(check[string](), check[int](), calls)
	isComparable[float64]()
	fmt.Println(pair("a", 1), calls)
}
