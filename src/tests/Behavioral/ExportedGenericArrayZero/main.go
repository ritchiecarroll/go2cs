package main

import "fmt"

// Package main is never imported, so its EXPORTED generics build the zero value of an array type
// argument exactly as its unexported ones do. A map read whose element type is a type parameter
// answers that same zero on a miss.

type pair struct {
	A [2]int
	S string
}

func Zero[T any]() T {
	var z T
	return z
}

func zero[T any]() T {
	var z T
	return z
}

func IsZero[T comparable](v T) bool {
	var z T
	return v == z
}

func New[T any]() *T { return new(T) }

// An exported generic that forwards its type parameter to another one.
func Wrap[T any]() []T { return []T{Zero[T](), zero[T]()} }

func Get[K comparable, V any](m map[K]V, k K) V { return m[k] }

func lookup[K comparable, V any](m map[K]V, k K) (V, bool) {
	v, ok := m[k]
	return v, ok
}

func Put[K comparable, V any](m map[K]V, k K, v V) { m[k] = v }

func main() {
	fmt.Println(Zero[[2]bool](), zero[[2]bool](), Zero[[2][3]int](), len(Zero[[4]string]()))
	fmt.Println(IsZero([2]int{0, 1}), IsZero([2]int{}), IsZero(0), IsZero(pair{}))
	fmt.Println(*New[[3]int](), Wrap[[2]int](), Zero[pair](), Zero[int]())

	m := map[string][2]int{"a": {1, 2}}
	fmt.Println(Get(m, "a"), Get(m, "z"), len(Get(m, "z")))
	v, ok := lookup(m, "z")
	fmt.Println(v, ok, len(v))
	Put(m, "b", [2]int{3, 4})
	fmt.Println(m["b"], len(m))
	n := map[int]string{}
	fmt.Printf("%q %v\n", Get(n, 1), Get(map[int]int{}, 1))
}
