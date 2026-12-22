// A generic element: one proxy class serves every instantiation of the pointer, inside generic code too.
package main

import "fmt"

type box[T any] struct{ v []T }

func (b *box[T]) Len() int { return len(b.v) }

func (b *box[T]) Move(v T) T {
	b.v = append(b.v, v)
	return b.v[0]
}

func (b *box[T]) All(v []T) []T { return append(b.v, v...) }

type aller[T any] interface{ All(T) T }

func every[T any, M aller[T]](m M, v T) T { return m.All(v) }

func same[T lener](v T) T { return v }

func open[T any](v T) int {
	b := &box[T]{}
	fmt.Println(walk[T](b, v))
	return size(b) + size(same(b))
}

func elements() {
	a, b := &box[int]{[]int{1}}, &box[string]{[]string{"a", "b"}}
	fmt.Println(size(a), size(b))
	fmt.Println(walk[int](a, 5), walk[string](b, "c"))
	fmt.Println(size(a), size(b), same(a) == a)
	fmt.Println(open(item{4}), open("x"))
	fmt.Println(every[[]int](a, []int{7}))
}
