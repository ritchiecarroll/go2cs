// The bits of 29 functions of math and math/cmplx, 500,000 arguments each (100,000 of them denormals), as a hash for each.
// On arm64 Go fuses operations and .NET does not, so the hashes are only comparable on amd64.
package main

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math"
	"math/cmplx"
	"math/rand/v2"
)

func main() {
	r := rand.New(rand.NewPCG(11, 12))
	const n = 100000
	sets := [][]float64{make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)}
	for i := range n {
		sets[0][i] = (r.Float64() - 0.5) * 4
		sets[1][i] = (r.Float64() - 0.5) * 80
		sets[2][i] = (r.Float64() - 0.5) * 1600
		sets[3][i] = math.Float64frombits(r.Uint64())
		sets[4][i] = math.Float64frombits(r.Uint64N(1<<(1+r.UintN(52))) | r.Uint64N(2)<<63)
	}
	abs := math.Abs
	fs := []struct {
		name string
		f    func(x float64) float64
	}{
		{"Exp", math.Exp}, {"Exp2", math.Exp2}, {"Expm1", math.Expm1},
		{"Pow(x,1.7)", func(x float64) float64 { return math.Pow(abs(x), 1.7) }}, {"Pow(1.1,x)", func(x float64) float64 { return math.Pow(1.1, x) }}, {"Pow(x,3)", func(x float64) float64 { return math.Pow(x, 3) }}, {"Pow(x,-0.5)", func(x float64) float64 { return math.Pow(abs(x), -0.5) }}, {"Pow(x,1/3)", func(x float64) float64 { return math.Pow(abs(x), 1.0/3) }},
		{"Sinh", math.Sinh}, {"Cosh", math.Cosh}, {"Tanh", math.Tanh}, {"Gamma", math.Gamma}, {"Lgamma", func(x float64) float64 { y, _ := math.Lgamma(x); return y }}, {"Erf", math.Erf}, {"Erfc", math.Erfc}, {"Erfinv", func(x float64) float64 { return math.Erfinv(math.Mod(x, 1)) }},
		{"Log", func(x float64) float64 { return math.Log(abs(x)) }}, {"Log2", func(x float64) float64 { return math.Log2(abs(x)) }}, {"Log10", func(x float64) float64 { return math.Log10(abs(x)) }}, {"Log1p", func(x float64) float64 { return math.Log1p(abs(x)) }},
		{"Sin", math.Sin}, {"Hypot", func(x float64) float64 { return math.Hypot(x, 3) }}, {"Asinh", math.Asinh}, {"Atanh", func(x float64) float64 { return math.Atanh(math.Mod(x, 1)) }},
		{"cmplx.Exp", func(x float64) float64 { return real(cmplx.Exp(complex(x, 1))) }}, {"cmplx.Pow", func(x float64) float64 { return imag(cmplx.Pow(complex(abs(x), 1), 1.5+0.5i)) }}, {"cmplx.Tanh", func(x float64) float64 { return real(cmplx.Tanh(complex(x, 0.3))) }},
	}
	e := rand.New(rand.NewPCG(1, 1))
	fs = append(fs, struct {
		name string
		f    func(x float64) float64
	}{"ExpFloat64", func(float64) float64 { return e.ExpFloat64() }}, struct {
		name string
		f    func(x float64) float64
	}{"NormFloat64", func(float64) float64 { return e.NormFloat64() }})
	var b [8]byte
	for _, f := range fs {
		w := fnv.New64a()
		for _, s := range sets {
			for _, x := range s {
				y := f.f(x)
				if y != y {
					y = math.NaN()
				}
				binary.LittleEndian.PutUint64(b[:], math.Float64bits(y))
				w.Write(b[:])
			}
		}
		fmt.Printf("%s %x\n", f.name, w.Sum64())
	}
}
