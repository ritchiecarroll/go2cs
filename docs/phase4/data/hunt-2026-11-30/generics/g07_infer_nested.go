package main

import "fmt"

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

func Identity[T any](x T) T { return x }

func main() {
	xs := []int{1, 2, 3, 4, 5}
	r := Reduce(Map(Filter(xs, func(x int) bool { return x%2 == 1 }), func(x int) float64 { return float64(x) / 2 }), "", func(a string, f float64) string { return a + fmt.Sprint(f) + ";" })
	fmt.Println(r)
	fmt.Println(Identity(Identity(int8(-3))), Map(Map(xs, Identity[int]), func(x int) uint8 { return uint8(x * 60) }))
	var u uint = Identity[uint](7)
	fmt.Printf("%T %v\n", Identity(u), Identity(1<<3))
}
