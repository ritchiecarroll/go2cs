// MathLogBits compares the bits of math.Log with Go's. On amd64 Go computes it in assembly, which gives another number than the
// portable log for a denormal, and the portable one stood in for it.
package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"runtime"
)

func hash(f func(float64) float64, inputs []float64) uint64 {
	h := fnv.New64a()

	for _, x := range inputs {
		bits := math.Float64bits(f(x))
		var b [8]byte

		for i := range b {
			b[i] = byte(bits >> (8 * i))
		}

		h.Write(b[:])
	}

	return h.Sum64()
}

func main() {
	for _, x := range []float64{0, math.Copysign(0, -1), 1, math.Inf(1), math.Inf(-1), math.NaN(), -1, -5e-324, -1e300} {
		fmt.Println(x, math.Log(x))
	}

	// The bits are the architecture's own: arm64 has no assembly for Log, and its compiler fuses the operations.
	if runtime.GOARCH != "amd64" {
		return
	}

	for _, x := range []float64{5e-324, 1e-323, 1e-310, 2.225073858507201e-308, 2.2250738585072014e-308, math.Sqrt2 / 2, math.Sqrt2, math.Nextafter(math.Sqrt2/2, 0),
		math.Nextafter(math.Sqrt2/2, 1), math.Nextafter(1, 0), math.Nextafter(1, 2), 0.1, 10, 1e300, math.MaxFloat64} {
		fmt.Println(x, math.Log(x), math.Log10(x), math.Log2(x), math.Log1p(x), math.Pow(x, 1.0/3))
	}

	for _, bits := range []uint64{0x7FF8000000000001, 0xFFF8000000000001, 0x7FF8000000000123, 0xFFF8000000000123} {
		fmt.Printf("%x\n", math.Float64bits(math.Log(math.Float64frombits(bits))))
	}

	random := rand.New(rand.NewPCG(1, 2))
	near, all, denormal := make([]float64, 50000), make([]float64, 50000), make([]float64, 50000)

	for i := range near {
		near[i] = random.Float64() * 40
		all[i] = math.Float64frombits(random.Uint64N(0x7FF0000000000000))
		denormal[i] = math.Float64frombits(random.Uint64N(1 << (1 + random.UintN(52))))
	}

	lgamma := func(x float64) float64 { v, _ := math.Lgamma(x); return v }
	cubeRoot := func(x float64) float64 { return math.Pow(x, 1.0/3) }

	for _, f := range []func(float64) float64{math.Log, math.Log10, math.Log2, math.Log1p, math.Asinh, math.Acosh, lgamma, cubeRoot} {
		fmt.Printf("%x %x %x\n", hash(f, near), hash(f, all), hash(f, denormal))
	}
}
