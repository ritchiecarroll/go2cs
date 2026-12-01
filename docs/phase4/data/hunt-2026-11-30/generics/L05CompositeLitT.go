package main

import "fmt"

type Box[T any] struct {
	V    T
	Tags []string
	Next *Box[T]
}

func Pair[T any](a, b T) []T            { return []T{a, b} }
func Arr[T any](a, b, c T) [3]T         { return [...]T{a, b, c} }
func One[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }
func Nest[T any](v T) Box[T]            { return Box[T]{V: v, Next: &Box[T]{V: v}} }

func main() {
	fmt.Println(Pair("a", "b"), Arr(1, 2, 3), One("k", 1.5))
	n := Nest(4)
	fmt.Println(n.V, n.Tags == nil, n.Next.V, n.Next.Next == nil)
	fmt.Printf("%+v\n", Box[string]{V: "s", Tags: []string{"t"}})
	ps := [][]int{Pair(1, 2), Pair(3, 4)}
	fmt.Println(ps, len(ps[1]))
}
