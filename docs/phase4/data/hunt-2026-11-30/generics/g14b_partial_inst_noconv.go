package main

import (
	"fmt"
	"strconv"
)

func MapTo[R, T any](xs []T, f func(T) R) []R {
	r := make([]R, 0, len(xs))
	for _, x := range xs {
		r = append(r, f(x))
	}
	return r
}

func Pair[A, B any](a A, b B) string { return fmt.Sprintf("%T/%T %v %v", a, b, a, b) }

type MyInt int

func main() {
	fmt.Println(MapTo([]MyInt{4, 5}, func(m MyInt) string { return strconv.Itoa(int(m)) }))
	fmt.Println(MapTo[float64]([]int{1, 2}, func(i int) float64 { return float64(i) / 2 }))
	fmt.Println(Pair[int8](3, 4), Pair[float32, MyInt](1, 2))
	f := Pair[string, int]
	fmt.Printf("%T %v\n", f, f("a", 9))
	g := MapTo[string, int]
	fmt.Println(len(g([]int{1}, strconv.Itoa)))
}
