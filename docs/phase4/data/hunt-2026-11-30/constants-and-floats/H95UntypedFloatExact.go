package main

import (
	"fmt"
	"math"
)

func main() {
	x := -0.0
	fmt.Println(x, 1/x, math.Signbit(x))
	const negz = -0.0
	fmt.Println(negz == 0, math.Signbit(negz))
	fmt.Println(4.9e-324 == 5e-324, 0.1+0.2 == 0.3)
	y := 0.1 + 0.2
	fmt.Println(y == 0.3)
	const third = 1.0 / 3.0
	fmt.Println(third+third+third == 1)
	fmt.Println(1e308*10/10, 1e-320*1e10)
	var f32 float32 = 0.1 + 0.2
	fmt.Println(f32, f32 == 0.3)
	const big = 1e400 / 1e300
	fmt.Println(big)
	z := -0.0 * 1
	fmt.Println(1 / z)
}
