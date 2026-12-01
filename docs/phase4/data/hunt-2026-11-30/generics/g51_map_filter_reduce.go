package main

import (
	"fmt"
	"strconv"
	"strings"
)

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

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[N Number](xs []N) N { return Reduce(xs, N(0), func(a N, x N) N { return a + x }) }

type Score int

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	strs := Map(evens, strconv.Itoa)
	fmt.Println(strings.Join(strs, ","), Sum(nums), Sum([]float64{0.5, 0.25}))
	scores := []Score{10, 20}
	fmt.Println(Sum(scores), Map(scores, func(s Score) string { return fmt.Sprint("s", int(s)) }))
	fmt.Println(Reduce([]string{"a", "b"}, 0, func(n int, s string) int { return n + len(s) }))
	fmt.Println(len(Filter([]int(nil), func(int) bool { return true })) == 0, Filter([]int(nil), func(int) bool { return true }) == nil)
}
