package main

import "fmt"

func id[T any](v T) T { return v }

type num interface{ ~int | ~string }
type structPtr[T any] interface{ *T }
type pair struct {
	A [2]int
	N int
}
type hasArr interface{ pair | int }

// a lift in a method of a generic type, beside a function and another type's method of the same name
type A[T num] struct{ v T }
type B[T any] struct{ v T }
type C[V any, K num] struct {
	k K
	v V
}

func (a A[T]) Get() T { s := id(struct{ V T }{a.v}); return s.V }
func (b B[T]) Get(mutate func(*T)) (T, T) {
	s := id(struct{ V T }{b.v})
	d := id(s)
	mutate(&d.V)
	return s.V, d.V
}
func (b *B[T]) Ptr(mutate func(*T)) (T, T) {
	s := id(&struct{ V T }{b.v})
	d := *s
	mutate(&d.V)
	return s.V, d.V
}
func (c C[V, K]) Both() string {
	return fmt.Sprintf("%+v", id(struct {
		A K
		B V
	}{c.k, c.v}))
}
func both[K num, V any](k K, v V) string {
	return fmt.Sprintf("%+v", id(&struct {
		A K
		B V
	}{k, v}))
}
func main() {
	m := func(x *[2]int) { x[0] = 9 }
	fmt.Println(A[int]{3}.Get())
	fmt.Println(B[[2]int]{[2]int{1, 2}}.Get(m))
	fmt.Println((&B[[2]int]{[2]int{1, 2}}).Ptr(m))
	fmt.Println(C[string, int]{1, "x"}.Both(), both(1, "x"))
}
