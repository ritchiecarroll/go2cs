package main

import "fmt"

type Table[K comparable, T any] struct{ m map[K]T }

func (t *Table[K, T]) Get(k K) (T, bool) {
	v, ok := t.m[k]
	return v, ok
}

func main() {
	t := &Table[string, [2]int]{m: map[string][2]int{}}
	z, ok := t.Get("zz")
	fmt.Println(z, ok)
}
