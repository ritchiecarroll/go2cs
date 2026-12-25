package main

import "fmt"

type Box[T any] struct{ v T }

type Plain struct{ v [2]int }

func mk[T any](v T) [3]Box[T] { return [3]Box[T]{{v}, 2: {v}} }

func main() {
	q := Box[[2]int]{[2]int{1, 2}}
	a := [...]Box[[2]int]{q, 2: q}
	b := [3]Box[[2]int]{1: q}
	c := []Box[[2]int]{q, 2: q}
	d := [...]Plain{{[2]int{1, 2}}, 2: {}}
	e := mk([2]int{3, 4})
	var f [2]Box[[2]int]
	g := make([]Box[[2]int], 2)
	fmt.Println(a, b, c, d, e, f, g)
	fmt.Println(a[1] == Box[[2]int]{}, len(a[1].v), len(b[0].v), len(c[1].v), len(e[1].v), len(f[1].v), len(g[1].v))
	a[1].v[1] = 5
	fmt.Println(a)
}
