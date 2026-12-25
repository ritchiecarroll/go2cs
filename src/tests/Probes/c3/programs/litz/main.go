package main

import "fmt"

type Pair[K, V any] struct {
	k K
	v V
}

type nest[V any] struct {
	n int
	p Pair[int, V]
}

func empty[A ~[2]T, T any](v T) A {
	a := A{}
	a[1] = v
	return a
}

func main() {
	p := Pair[int, [3]int]{k: 1}
	p.v[2] = 4
	fmt.Println(p, Pair[int, [2][3]int]{k: 1}, &Pair[int, [3]string]{k: 1})
	fmt.Println([]Pair[int, [2]int]{{k: 1}, {v: [2]int{1, 2}}})
	fmt.Println(empty[[2]int](5))
	fmt.Println(Pair[int, [3]int]{}, nest[[2]int]{n: 1})
}
