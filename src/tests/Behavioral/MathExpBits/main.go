// MathExpBits compares the bits of math.Exp with Go's. On amd64 Go computes it in assembly, by another algorithm than the
// portable exp that stood in for it, and the last bit differed for many arguments: in Exp, and in what is built on it.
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
	for _, x := range []float64{0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1), math.NaN(), 710, -746, -1e10, -1e300, math.MaxFloat64} {
		fmt.Println(x, math.Exp(x))
	}

	// The bits are the architecture's own: arm64's assembly fuses its operations, and so does its compiler.
	if runtime.GOARCH != "amd64" {
		return
	}

	for _, x := range []float64{1, -1, 0.5, 10, 100.25, 1e-300, 5e-324, 709.782712893384, 709.78271289338397, -708.4, -744.44, -745.1332191019411, -745.1332191019412} {
		fmt.Println(x, math.Exp(x))
	}

	random := rand.New(rand.NewPCG(1, 2))
	near, far := make([]float64, 50000), make([]float64, 50000)

	for i := range near {
		near[i] = (random.Float64() - 0.5) * 40
		far[i] = (random.Float64() - 0.5) * 1500
	}

	fmt.Printf("%x %x\n", hash(math.Exp, near), hash(math.Exp, far))

	for _, f := range []func(float64) float64{math.Sinh, math.Cosh, math.Tanh, math.Erf, math.Gamma, func(x float64) float64 { return math.Pow(math.Abs(x), 1.7) }} {
		fmt.Printf("%x\n", hash(f, near))
	}

	normal := rand.New(rand.NewPCG(3, 4))
	fmt.Printf("%x\n", hash(func(float64) float64 { return normal.ExpFloat64() + normal.NormFloat64() }, near))
}
