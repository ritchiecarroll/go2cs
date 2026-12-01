package main

import (
	"fmt"
	"math"
	"slices"
)

func eq[T comparable](a, b T) bool { return a == b }
func idx[T comparable](s []T, v T) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

type P struct{ F float64 }

func main() {
	nan := math.NaN()
	fmt.Println(eq(nan, nan), eq(1.0, 1.0), eq(math.Copysign(0, -1), 0))
	fmt.Println(eq(P{nan}, P{nan}), eq([1]float64{nan}, [1]float64{nan}))
	fmt.Println(eq[any](nan, nan), eq(float32(nan), float32(nan)))
	fmt.Println(idx([]float64{1, nan}, nan), slices.Index([]float64{1, nan}, nan), slices.Contains([]float64{nan}, nan))
	fmt.Println(slices.Equal([]float64{nan}, []float64{nan}))
	m := map[float64]bool{}
	m[nan] = true
	fmt.Println(len(m))
}
