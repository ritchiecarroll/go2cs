// An element of a slice, array or map of pointers may be written without its type, `[]*Box[T]{{V: x}}`, in a generic
// function as anywhere else, and copies a type parameter's value into the struct it allocates.
package main

import "fmt"

type Box[T any] struct {
	V T
	n int
}

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func boxes[T any](x T) []*Box[T] {
	return []*Box[T]{{V: x}, {x, 2}, {n: 3}}
}

func table[K comparable, V any](k K, v V) map[K]*Pair[K, V] {
	return map[K]*Pair[K, V]{k: {Key: k, Val: v}}
}

func fixed[T any](x T) [2]*Box[T] {
	return [2]*Box[T]{1: {V: x, n: 1}}
}

// boxed holds the value in an interface slot of the element.
func boxed[T any](x T) []*Pair[string, any] {
	return []*Pair[string, any]{{"x", x}, {Key: "y", Val: x}}
}

func (b *Box[T]) both(x T) []*Box[T] {
	return []*Box[T]{b, {V: x}}
}

func main() {
	arr := [2]int{1, 2}
	b := boxes(arr)
	b[0].V[0] = 10
	b[1].V[1] = 20
	fmt.Println(arr, b[0].V, b[1].V, b[2].V, b[0].n, b[1].n, b[2].n)

	t := table("k", arr)
	t["k"].Val[0] = 30
	fmt.Println(arr, t["k"].Key, t["k"].Val)

	f := fixed("s")
	fmt.Println(f[0] == nil, f[1].V, f[1].n)

	p := boxed(arr)
	arr[0] = 5
	fmt.Println(arr, p[0].Key, p[0].Val, p[1].Key, p[1].Val)

	c := b[0].both(arr)
	c[1].V[0] = 6
	fmt.Println(arr, c[0].V, c[1].V)
}
