package main

import (
	"fmt"
	"math"
)

func main() {
	for _, f := range []float64{0, 1, -1, 0.1, 0.1 + 0.2, 1e20, 1e21, 1e-4, 1e-5, 123456789, 1.5e300, math.Inf(-1), math.NaN(), math.Copysign(0, -1), 100, 2.5, 1.0 / 3} {
		fmt.Println(f, fmt.Sprintf("%g %e %.3f %v", f, f, f, f))
	}
	for _, f := range []float32{0.1, 1.0 / 3, 16777217, 1e10, 3.4e38} {
		fmt.Println(f, fmt.Sprintf("%g %v", f, f))
	}
	fmt.Println(float32(0.1)*3, float64(float32(0.1)))
	fmt.Printf("%6.2f|%-8.3g|%+.1e|%08.3f\n", math.Pi, math.Pi, math.Pi, -math.Pi)
}
