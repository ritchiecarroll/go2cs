package main

import (
	"fmt"
	"sync/atomic"
)

// A slice, array, map, channel or func type declared in a generic function or method lifts with the type parameters
// it names (`type ts []T` in `func (b *bag[T])` is `size_ts<T>`), as a local struct does; a local type naming one
// parameter of two binds that one alone.

type bag[T any] struct{ items []T }

func (b *bag[T]) size() int {
	type ts []T
	s := ts(b.items)
	return len(s)
}

func localKinds[K comparable, V any](k K, v V) string {
	type ch chan V
	type fn func(K) V
	type arr [2]V
	type nest []arr
	type ap atomic.Pointer[V]
	c := make(ch, 1)
	c <- v
	f := fn(func(K) V { return v })
	a := arr{v, v}
	n := nest{a, a}
	var q ap
	(*atomic.Pointer[V])(&q).Store(&a[1])
	return fmt.Sprint(<-c, f(k), len(a), len(n), *(*atomic.Pointer[V])(&q).Load())
}

func localOneOfTwo[K comparable, V any](k K, v V) int {
	type vs []V
	type ks map[K]vs
	m := ks{k: vs{v, v}}
	return len(m[k])
}

func localTypes() {
	b := &bag[string]{items: []string{"a", "b", "c"}}
	fmt.Println("local types", b.size(), localKinds("k", 7), localOneOfTwo(1, "x"))
}
