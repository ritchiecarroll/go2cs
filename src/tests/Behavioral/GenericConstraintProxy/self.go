// A constraint naming its own type parameter, over a generic element.
package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }

type node[T any] struct {
	n int
	v T
}

func (a *node[T]) Less(b *node[T]) bool { return a.n < b.n }

func least[T Lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}

type tree[T Lesser[T]] struct{ root T }

func (t *tree[T]) min(v T) T { return least(t.root, v) }

func in[V any](a, b V) (V, V) {
	x, y := &node[V]{2, a}, &node[V]{1, b}
	t := &tree[*node[V]]{x}
	var m *node[V] = t.min(y)
	return least(x, y).v, m.v
}

func selfNaming() {
	a, b := &node[int]{1, 5}, &node[int]{2, 6}
	fmt.Println(least(a, b).v)
	c, d := &node[string]{3, "c"}, &node[string]{2, "d"}
	fmt.Println(least(c, d).v)
	t := &tree[*node[string]]{c}
	var m *node[string] = t.min(d)
	fmt.Println(m.v)
	fmt.Printf("%T %T\n", t, m)
	fmt.Println(in(1, 2))
	fmt.Println(in("a", "b"))
}
