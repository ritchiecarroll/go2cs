package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
)

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	xs := make([]float64, 200000)
	for i := range xs {
		xs[i] = (r.Float64() - 0.5) * 40
	}
	for _, f := range []struct {
		name string
		f    func(float64) float64
	}{{"Exp", math.Exp}, {"Exp2", math.Exp2}, {"Expm1", math.Expm1}, {"Log", func(x float64) float64 { return math.Log(math.Abs(x)) }}, {"Log1p", func(x float64) float64 { return math.Log1p(math.Abs(x)) }}, {"Sin", math.Sin}, {"Tan", math.Tan}, {"Atan", math.Atan}, {"Sinh", math.Sinh}, {"Erf", math.Erf}, {"Gamma", math.Gamma}, {"Pow", func(x float64) float64 { return math.Pow(math.Abs(x), 1.7) }}, {"Sqrt", func(x float64) float64 { return math.Sqrt(math.Abs(x)) }}, {"Cbrt", math.Cbrt}, {"Hypot", func(x float64) float64 { return math.Hypot(x, 3.3) }}, {"Floor", math.Floor}, {"FMA", func(x float64) float64 { return math.FMA(x, 1.1, 0.3) }}, {"mul", func(x float64) float64 { return x*1.1 + 0.3 }}, {"Lgamma", func(x float64) float64 { y, _ := math.Lgamma(math.Abs(x)); return y }}, {"J0", math.J0}} {
		h := fnv.New64a()
		var b [8]byte
		for _, x := range xs {
			u := math.Float64bits(f.f(x))
			for i := range b {
				b[i] = byte(u >> (8 * i))
			}
			h.Write(b[:])
		}
		fmt.Printf("%s %x\n", f.name, h.Sum64())
	}
}
