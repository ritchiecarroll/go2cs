package main

import (
	"fmt"
	"math"
)

type Level uint32

func main() {
	for _, f := range []float64{-1, -1.5, -129, 5e9, 3} {
		fmt.Println(f, uint32(int64(f)), Level(int64(f)), uint64(int64(f)), uint(int64(f)), uint8(int64(f)))
	}
	n := math.NaN()
	fmt.Println(int(n), int32(n))
}
