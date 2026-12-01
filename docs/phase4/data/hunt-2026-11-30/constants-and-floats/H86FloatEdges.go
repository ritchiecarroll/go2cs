package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	zero := 0.0
	fmt.Println(1/zero, -1/zero, zero/zero)
	fmt.Println(math.SmallestNonzeroFloat64, math.MaxFloat64, math.SmallestNonzeroFloat64/2)
	fmt.Println(float32(math.SmallestNonzeroFloat32), math.MaxFloat32)
	negz := math.Copysign(0, -1)
	fmt.Println(math.Float64bits(negz), math.Float32bits(float32(negz)))
	fmt.Println(math.Mod(7, -3), math.Mod(-7, 3), math.Remainder(7, 3))
	fmt.Println(math.Trunc(-2.5), math.Round(-2.5), math.RoundToEven(2.5), math.Floor(-0.5))
	f, err := strconv.ParseFloat("1e400", 64)
	fmt.Println(f, err)
	g, err := strconv.ParseFloat("0x1p-2", 64)
	fmt.Println(g, err)
	fmt.Println(strconv.FormatFloat(0.1, 'e', -1, 32), strconv.FormatFloat(1.0/3, 'g', 5, 64))
	fmt.Println(5e-324, 4.9e-324 == 5e-324)
	var d float64 = 1 << 62
	fmt.Println(int64(d), uint64(d*2))
}
