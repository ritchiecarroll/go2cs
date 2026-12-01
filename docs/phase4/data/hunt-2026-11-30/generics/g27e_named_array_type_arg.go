package main

import "fmt"

type Cell[T any] struct{ V T }

type A2 [2]int

type Pair struct {
	C Cell[A2]
}

type Table[K comparable, T any] struct{ m map[K]Cell[T] }

func (t *Table[K, T]) Get(k K) (T, bool) {
	c, ok := t.m[k]
	return c.V, ok
}

func main() {
	var c Cell[A2]
	m := map[string]Cell[A2]{}
	d := m["x"]
	var p Pair
	e := Cell[A2]{}
	q := new(Cell[A2])
	s := make([]Cell[A2], 1)
	t := &Table[string, A2]{m: map[string]Cell[A2]{}}
	z, ok := t.Get("zz")
	fmt.Println(c, d, p, e, *q, s, z, ok)
	x := Cell[A2]{A2{1, 2}}
	m["k"] = x
	y := m["k"]
	y.V[0] = 9
	fmt.Println(x, m["k"], y)
}
