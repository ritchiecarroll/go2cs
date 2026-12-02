package main

import "fmt"

// Go copies an array, or a struct holding one, at every value transfer, a generic one included:
// the copy must not see a later write to its source.

type A struct {
	Arr [2]int
}

type Box[T any] struct {
	V T
}

func id[T any](x T) T { return x }

func mutate[T any](x T, f func(*T)) { f(&x) }

func put[T any](v T) Box[T] { return Box[T]{v} }

func main() {
	s := A{[2]int{1, 2}}
	t := id(s)
	t.Arr[0] = 9
	fmt.Println("type-parameter argument:", s, t)

	a := [2]int{1, 2}
	mutate(a, func(p *[2]int) { p[0] = 7 })
	fmt.Println("type-parameter argument, address taken:", a)

	b := put([2]int{1, 2})
	c := b
	c.V[0] = 9
	fmt.Println("generic struct copy:", b, c)

	bs := put(A{[2]int{1, 2}})
	cs := bs
	cs.V.Arr[0] = 9
	fmt.Println("generic struct copy, struct argument:", bs, cs)

	// Near misses: a type argument without an array copies as a C# struct does.
	n := 5
	m := id(n)
	m++
	fmt.Println("type-parameter argument, int:", n, m)

	bi := put(1)
	ci := bi
	ci.V = 2
	fmt.Println("generic struct copy, int:", bi, ci)
}
