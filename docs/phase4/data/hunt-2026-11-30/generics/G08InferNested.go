package main

import (
	"cmp"
	"fmt"
)

func Map[T, U any](xs []T, f func(T) U) []U {
	var r []U
	for _, x := range xs {
		r = append(r, f(x))
	}
	return r
}

func Filter[T any](xs []T, f func(T) bool) []T {
	var r []T
	for _, x := range xs {
		if f(x) {
			r = append(r, x)
		}
	}
	return r
}

func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	for _, x := range xs {
		init = f(init, x)
	}
	return init
}

func Ptr[T any](v T) *T    { return &v }
func Deref[T any](p *T) T  { return *p }
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(Reduce(Map(Filter([]int{1, 2, 3, 4, 5}, func(i int) bool { return i%2 == 1 }),
		func(i int) float64 { return float64(i) / 2 }), "", func(a string, f float64) string { return a + fmt.Sprint(f) + ";" }))
	fmt.Println(*Deref(Ptr(Ptr(3))))
	fmt.Printf("%T %v\n", Max(1, 2.5), Max(1, 2.5))
	fmt.Printf("%T %v\n", Max('a', 'b'), Max('a', 'b'))
	fmt.Println(Max(Max("a", "c"), "b"))
	fmt.Println(len(Map([]string{"x", "yy"}, func(s string) []byte { return []byte(s) })[1]))
}
