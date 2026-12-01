package main

import (
	"fmt"
	"strconv"
)

func Convert[To, From interface{ ~int | ~int8 | ~float64 | ~uint8 }](f From) To { return To(f) }

func MapTo[R, T any](xs []T, f func(T) R) []R {
	r := make([]R, 0, len(xs))
	for _, x := range xs {
		r = append(r, f(x))
	}
	return r
}

type MyInt int

func main() {
	fmt.Println(Convert[float64](3), Convert[int8](300), Convert[uint8](-1.0+0.5+0.5))
	fmt.Println(Convert[int](MyInt(7)), Convert[MyInt](2.9))
	fmt.Println(MapTo(MyIntSlice(), func(m MyInt) string { return strconv.Itoa(int(m)) }))
	fmt.Println(MapTo[float64]([]int{1, 2}, func(i int) float64 { return float64(i) / 2 }))
	f := Convert[float64, int]
	fmt.Printf("%T %v\n", f, f(9))
}

func MyIntSlice() []MyInt { return []MyInt{4, 5} }
