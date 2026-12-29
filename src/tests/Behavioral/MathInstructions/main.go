// The functions of math that Go's compiler writes as one machine instruction: Sqrt, Floor, Ceil, Trunc, RoundToEven and FMA.
// Their numbers, and the bits of the NaNs, which are the instruction's and not those of the Go bodies in package math.
package main

import (
	"fmt"
	"math"
)

var (
	negative  = -1.0
	zero      = 0.0
	one       = 1.0
	inf       = math.Inf(1)
	signaling = math.Float64frombits(0x7ff0000000001234)
	quiet     = math.Float64frombits(0xfff8000000004321)
)

func bits(name string, x float64) {
	fmt.Printf("%-24s %016x\n", name, math.Float64bits(x))
}

func nans() {
	bits("Sqrt(-1)", math.Sqrt(negative))
	bits("Sqrt(-Inf)", math.Sqrt(-inf))
	bits("Sqrt(signaling)", math.Sqrt(signaling))
	bits("Sqrt(quiet)", math.Sqrt(quiet))

	f := math.Sqrt
	bits("a func value of Sqrt", f(negative))
	bits("Pow(-1, 0.5)", math.Pow(negative, 0.5))
	fmt.Printf("%-24s %08x\n", "float32(Sqrt(-1))", math.Float32bits(float32(math.Sqrt(float64(float32(negative))))))

	bits("Floor(signaling)", math.Floor(signaling))
	bits("Floor(quiet)", math.Floor(quiet))
	bits("Ceil(signaling)", math.Ceil(signaling))
	bits("Ceil(quiet)", math.Ceil(quiet))
	bits("Trunc(signaling)", math.Trunc(signaling))
	bits("Trunc(quiet)", math.Trunc(quiet))
	bits("RoundToEven(signaling)", math.RoundToEven(signaling))
	bits("RoundToEven(quiet)", math.RoundToEven(quiet))
	bits("FMA(signaling, 1, 1)", math.FMA(signaling, one, one))
	bits("FMA(1, 1, quiet)", math.FMA(one, one, quiet))
	bits("FMA(Inf, 0, 1)", math.FMA(inf, zero, one))
}

func numbers() {
	values := []float64{
		0, math.Copysign(0, -1), 0.25, -0.25, 0.5, -0.5, 1.5, -1.5, 2.5, -2.5, 3.5, 0.49999999999999994, 4503599627370495.5,
		-4503599627370497.5, 1 << 53, 1e300, -1e300, math.SmallestNonzeroFloat64, math.MaxFloat64, inf, -inf,
	}

	for _, x := range values {
		fmt.Printf("%g: %g %g %g %g %g\n", x, math.Sqrt(math.Abs(x)), math.Floor(x), math.Ceil(x), math.Trunc(x), math.RoundToEven(x))
	}

	for i, x := range values {
		y, z := values[(i*5+3)%len(values)], values[(i*7+1)%len(values)]
		if r := math.FMA(x, y, z); r == r {
			fmt.Printf("FMA(%g, %g, %g) = %g\n", x, y, z, r)
		}
	}

	// One rounding, where the product and the sum in two steps have two.
	fmt.Println(math.FMA(0.1, 10, -1), math.FMA(1+0x1p-30, 1+0x1p-30, -1-0x1p-29) == 0x1p-60)
	fmt.Println(math.FMA(0x1p-1074, 0.5, 0), math.FMA(0x1p-1022, 0x1p-52, -0x1p-1074), math.FMA(math.MaxFloat64, 2, -math.MaxFloat64))
	fmt.Println(math.Hypot(3, 4), math.Sqrt2 == math.Sqrt(2), math.Sqrt(0x1p-1074))
}

func main() {
	nans()
	numbers()
}
