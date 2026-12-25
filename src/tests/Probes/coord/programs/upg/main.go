package main

import (
	"fmt"
	"slices"
	"unsafe"
)

func contains(path []unsafe.Pointer, item unsafe.Pointer) bool { return slices.Contains(path, item) }

func index(path []unsafe.Pointer, item unsafe.Pointer) int { return slices.Index(path, item) }

func same[T comparable](a, b T) bool { return a == b }

func show[T any](v T) string { return fmt.Sprintf("%T", v) }

func put[K comparable, V any](m map[K]V, k K, v V) { m[k] = v }

func box[T any](v T) *T { return &v }

type holder[T comparable] struct{ v T }

func (h *holder[T]) set(v T) { h.v = v }

func (h holder[T]) is(v T) bool { return h.v == v }

func use(p unsafe.Pointer, q *int) {
	fmt.Println(same(p, unsafe.Pointer(q)), same(p, nil), show(p), *(*int)(*box(p)))
	h := holder[unsafe.Pointer]{p}
	fmt.Println(h.is(p), h.is(nil))
	h.set(nil)
	fmt.Println(h.is(p), h.is(nil))
	m := map[unsafe.Pointer]string{}
	put(m, p, "p")
	fmt.Println(m[p], len(m), m[unsafe.Pointer(q)])
	n := map[string]unsafe.Pointer{}
	put(n, "k", p)
	fmt.Println(n["k"] == p)
	s := append([]unsafe.Pointer{}, p, nil)
	s = slices.Insert(s, 1, p)
	fmt.Println(len(s), slices.Equal(s, []unsafe.Pointer{p, p, nil}), slices.Repeat([]unsafe.Pointer{p}, 2)[1] == p)
}

func main() {
	a, b := 1, 2
	pa, pb := unsafe.Pointer(&a), unsafe.Pointer(&b)
	path := []unsafe.Pointer{pa}
	fmt.Println(contains(path, pa), contains(path, pb), index(path, pa), index(path, pb), index(nil, pa))
	use(pa, &a)
	use(pb, &a)
}
