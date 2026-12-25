package main

import (
	"fmt"
	"slices"
	"unsafe"
)

type set[T comparable] struct{ m map[T]int }

func (s *set[T]) add(v T) {
	if s.m == nil {
		s.m = map[T]int{}
	}
	s.m[v]++
}
func (s *set[T]) has(v T) bool { _, ok := s.m[v]; return ok }

func same[T comparable](a, b T) bool            { return a == b }
func kind[T any](v T) string                    { return fmt.Sprintf("%T", v) }
func asAny[T any](v T) any                      { return v }
func first[T any](vs ...T) T                    { return vs[0] }
func pair[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }
func pick[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}
func ptrOf[T any](v T) *T                   { return &v }
func apply[T any](v T, f func(T) bool) bool { return f(v) }
func show[T any](tag string, v T)           { fmt.Println(tag, fmt.Sprintf("%T", v)) }

type up = unsafe.Pointer
type named unsafe.Pointer

func late(p unsafe.Pointer) {
	defer show("7 deferred", p)
	done := make(chan bool)
	go func() { show("7 go", p); done <- true }()
	<-done
}

type keep struct{ p unsafe.Pointer }

// The pointers are parameters, a field and a result here, where main's were locals.
func (k keep) held(q unsafe.Pointer) string {
	return fmt.Sprint(same(k.p, q), " ", kind(k.p), " ", same(q, k.get()), " ", kind(k.get()), " ", slices.Contains([]unsafe.Pointer{q}, k.p))
}
func (k keep) get() unsafe.Pointer { return k.p }

func main() {
	var x, y int64 = 1, 2
	fmt.Println(8, keep{unsafe.Pointer(&x)}.held(unsafe.Pointer(&x)), keep{}.held(nil))
	body(unsafe.Pointer(&x), unsafe.Pointer(&y), nil, &y)
}

func body(p, q, nilp unsafe.Pointer, py *int64) {
	y := *py
	// 1: inferred from one or two arguments
	fmt.Println(1, same(p, p), same(p, q), same(p, nilp), same(nilp, nil), kind(p), kind(nilp))
	// 2: written out
	fmt.Println(2, same[unsafe.Pointer](p, q), kind[unsafe.Pointer](p), kind[any](p), same[any](p, p), same[any](p, uintptr(p)))
	// 3: results
	a := asAny(p)
	_, isP := a.(unsafe.Pointer)
	_, isU := a.(uintptr)
	r := pick(true, p, q)
	fmt.Println(3, isP, isU, r == p, *(*int64)(r), *(*int64)(first(q, p)), *ptrOf(p) == p)
	// 4: containers
	var s set[unsafe.Pointer]
	s.add(p)
	m := pair(p, q)
	fmt.Println(4, s.has(p), s.has(q), m[p] == q, len(m), slices.Contains([]unsafe.Pointer{p}, q), slices.Index([]unsafe.Pointer{q, p}, p))
	// 5: an alias, a defined type, a func argument
	var ap up = p
	n := named(q)
	fmt.Println(5, same(ap, p), kind(ap), same(n, named(q)), same(n, named(p)), kind(n), apply(p, func(v unsafe.Pointer) bool { return v == p }))
	// 6: beside uintptr
	u := uintptr(p)
	fmt.Println(6, same(u, uintptr(p)), kind(u), same(unsafe.Pointer(nil), nilp), slices.Max([]uintptr{1, 2}), kind(unsafe.Pointer(&y)))
	late(p)
}
