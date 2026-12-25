package main

import "fmt"

type pair[K comparable, V any] struct {
	k K
	v V
	buf [4]byte
}

type table[K comparable, V any] [4]*pair[K, V]

func (t *table[K, V]) add(i int, k K, v V) { t[i] = &pair[K, V]{k: k, v: v} }

func (t *table[K, V]) has(i int) bool { return t[i] != nil }

func main() {
	var t table[string, int]
	t.add(2, "mov", 7)
	for i := range t {
		fmt.Println(i, t.has(i))
	}
	fmt.Println(t[2].k, t[2].v)
}
