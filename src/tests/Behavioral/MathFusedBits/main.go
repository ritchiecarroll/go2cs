// MathFusedBits compares the bits of math.Exp, Exp2, Log and Hypot with Go's, on every architecture. On arm64 Go computes them
// with fused multiply-adds, by its assembly or by its compiler, and the last digit is another one than on amd64.
package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
)

func hash(f func(a, b float64) float64, inputs []float64) uint64 {
	h := fnv.New64a()

	for i, x := range inputs {
		bits := math.Float64bits(f(x, inputs[len(inputs)-1-i]))
		var b [8]byte

		for i := range b {
			b[i] = byte(bits >> (8 * i))
		}

		h.Write(b[:])
	}

	return h.Sum64()
}

func main() {
	special := []float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), math.NaN(), 5e-324, 1e-310, 2.2250738585072014e-308, 1e-9, -1e-9, 0x1p-28,
		709.782712893384, 709.78271289338397, 710, -708.4, -744.44, -745.1332191019411, -745.1332191019412, 1023.9999999999999, 1024, -1022.5, -1074, -1074.5, 1e300, math.MaxFloat64}

	for _, x := range special {
		fmt.Println(x, math.Exp(x), math.Exp2(x), math.Log(x), math.Hypot(x, 3), math.Hypot(-2, x), math.Hypot(x, x))
	}

	// The first arguments of each function where one rounding and two give another digit.
	fmt.Println(math.Hypot(2, 5), math.Hypot(515.2126285020654, 813.6399609900968), math.Log(176), math.Log(0.64), math.Log(1.435654951192872))
	fmt.Println(math.Exp(1.2009861519613594), math.Exp2(23.640930060960386))

	random := rand.New(rand.NewPCG(1, 2))
	near, far, all, whole := make([]float64, 50000), make([]float64, 50000), make([]float64, 50000), make([]float64, 50000)

	for i := range near {
		near[i] = (random.Float64() - 0.5) * 40
		far[i] = (random.Float64() - 0.5) * 2200
		all[i] = math.Float64frombits(random.Uint64N(0x7FF0000000000000))
		whole[i] = float64(1 + random.IntN(1000))
	}

	for _, f := range []struct {
		name string
		call func(a, b float64) float64
	}{
		{"Exp", func(a, _ float64) float64 { return math.Exp(a) }},
		{"Exp2", func(a, _ float64) float64 { return math.Exp2(a) }},
		{"Log", func(a, _ float64) float64 { return math.Log(math.Abs(a)) }},
		{"Hypot", math.Hypot},
	} {
		fmt.Printf("%s %x %x %x %x\n", f.name, hash(f.call, near), hash(f.call, far), hash(f.call, all), hash(f.call, whole))
	}
}
