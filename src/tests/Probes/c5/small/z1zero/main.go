package main

import "fmt"

type block struct {
	n   int
	sum [4]int
}

type holder[T any] struct {
	name string
	v    T
}

func many[T any](n int) []T { return make([]T, n) }
func two[T any]() [2]T      { var a [2]T; return a }
func hold[T any](s string) holder[T] {
	return holder[T]{name: s}
}
func closed[T any]() T {
	c := make(chan T)
	close(c)
	return <-c
}
func miss[K comparable, V any](m map[K]V, k K) V { return m[k] }

func main() {
	fmt.Println(many[block](2))
	fmt.Println(two[block]())
	fmt.Println(hold[block]("a"))
	fmt.Println(closed[block]())
	fmt.Println(miss(map[string]block{"a": {}}, "b"))
	bs := many[block](1)
	fmt.Println(len(bs[0].sum))
}
