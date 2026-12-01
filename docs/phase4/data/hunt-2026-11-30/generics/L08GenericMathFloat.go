package main

import (
	"fmt"
	"math"
)

func Mean[T ~float32 | ~float64](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s / T(len(xs))
}

func Clamp[T ~float32 | ~float64 | ~int](v, lo, hi T) T {
	return max(lo, min(v, hi))
}

func main() {
	fmt.Println(Mean([]float64{1, 2, 4}), Mean([]float32{0.1, 0.2}), Mean([]float64{}))
	fmt.Println(Clamp(5, 0, 3), Clamp(-1.5, 0, 1), Clamp(float32(0.5), 0, 1))
	fmt.Println(Mean([]float64{math.Inf(1), 1}), math.IsNaN(float64(Mean([]float32{}))))
}
