package main

import "fmt"

func Map[T, R any](s []T, f func(T) R) []R {
	r := make([]R, 0, len(s))
	for _, x := range s {
		r = append(r, f(x))
	}
	return r
}

type Num interface{ ~int | ~float64 | ~complex128 }

func Sum[T Num](s []T) T {
	var t T = 0
	for _, x := range s {
		t += x
	}
	return t
}
func main() {
	fmt.Println(Map([]int{1, 2}, func(i int) string { return fmt.Sprint(i) }), Sum([]float64{1, 2.5}))
}
