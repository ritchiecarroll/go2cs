package main

import (
	"fmt"
	"strconv"
)

func Compose[A, B, C any](f func(A) B, g func(B) C) func(A) C {
	return func(a A) C { return g(f(a)) }
}

func Apply[T any](n int, f func(T) T, x T) T {
	for i := 0; i < n; i++ {
		x = f(x)
	}
	return x
}

var double = Apply[int]

func Counter[T int | float64]() func(T) T {
	var total T
	return func(d T) T { total += d; return total }
}

func main() {
	h := Compose(strconv.Itoa, func(s string) int { return len(s) })
	fmt.Println(h(12345))
	fmt.Println(double(3, func(i int) int { return i * 2 }, 1))
	var f func(int, func(string) string, string) string = Apply[string]
	fmt.Println(f(2, func(s string) string { return s + "!" }, "hi"))
	c := Counter[float64]()
	c(1.5)
	fmt.Println(c(2))
	fs := []func(int) int{Compose(func(i int) int { return i + 1 }, func(i int) int { return i * 3 })}
	fmt.Println(fs[0](2))
}
