package main

import (
	"fmt"
	"math"
)

func which(x float64) string {
	switch x {
	case math.NaN():
		return "nan-case"
	case 0:
		return "zero"
	case math.Inf(1):
		return "inf"
	}
	return "default"
}

func main() {
	nan := math.NaN()
	negz := math.Copysign(0, -1)
	fmt.Println(which(nan), which(negz), which(0), which(math.Inf(1)))
	fmt.Println(nan < 1, nan > 1, nan == nan, nan != nan, nan <= nan)
	fmt.Println(negz == 0, 1/negz, math.Signbit(negz))
	fmt.Println(math.Max(nan, 1), math.Min(negz, 0), math.Signbit(math.Min(negz, 0)))
	fmt.Println(min(nan, 1.0), max(1.0, nan), min(negz, 0), math.Signbit(min(0, negz)))
	var i any = nan
	fmt.Println(i == i)
	f32 := float32(nan)
	fmt.Println(f32 == f32, float64(f32) != float64(f32))
}
