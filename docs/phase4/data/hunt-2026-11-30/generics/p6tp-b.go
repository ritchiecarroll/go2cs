package main

import "fmt"

func Named[T any]() (z T) { return }

func Make[T any](n int) []T { return make([]T, n) }

func Arr[T any]() [2]T {
	var a [2]T
	return a
}

type W[T any] struct{ v T }

func Field[T any]() T {
	var w W[T]
	return w.v
}

func Recv[T any]() T {
	ch := make(chan T)
	close(ch)
	return <-ch
}

func Assert[T any](x any) T {
	v, _ := x.(T)
	return v
}

func Deref[T any]() T { return *new(T) }

func MapOk[K comparable, V any](m map[K]V, k K) V {
	if v, ok := m[k]; ok {
		return v
	}
	var z V
	return z
}

func Nested[K comparable, V any](m map[K]map[K]V, k K) V { return m[k][k] }

func Lit[K comparable, V any](k K) V { return map[K]V{}[k] }

func main() {
	fmt.Println(len(Named[[2]int]()), len(Make[[2]int](1)[0]), len(Arr[[2]int]()[1]), len(Field[[2]int]()))
	fmt.Println(len(Recv[[2]int]()), len(Assert[[2]int]("s")), len(Deref[[2]int]()))
	fmt.Println(MapOk(map[string][2]int{}, "a"), Nested(map[string]map[string][2]int{}, "a"), Lit[string, [2]int]("a"))
}
