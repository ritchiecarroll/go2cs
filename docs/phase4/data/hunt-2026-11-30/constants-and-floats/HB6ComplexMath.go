package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

func main() {
	fmt.Println(cmplx.Sqrt(-1), cmplx.Sqrt(complex(-4, 0)), cmplx.Sqrt(complex(-4, math.Copysign(0, -1))))
	fmt.Println(cmplx.Exp(complex(0, math.Pi)), cmplx.Log(-1), cmplx.Pow(0, 0), cmplx.Pow(0, 1))
	fmt.Println(cmplx.Abs(complex(3, 4)), cmplx.Phase(-1), cmplx.Conj(1+2i), cmplx.Inf())
	a := complex(1.5, -2.5)
	fmt.Printf("%v %g %.3f %e %+.1f\n", a, a, a, a, a)
	var c64 complex64 = complex(float32(0.1), float32(0.2))
	fmt.Println(c64, real(c64)*3, c64*c64)
	n := complex(math.NaN(), 1)
	fmt.Println(n, real(n) != real(n), n*2, cmplx.IsNaN(n), cmplx.IsInf(complex(math.Inf(1), math.NaN())))
	z := complex(math.Copysign(0, -1), 0)
	fmt.Println(z == 0, z, -a, a*a, a-a, a+1)
	x := 2 + 3i
	x *= x
	x += 1
	fmt.Println(x, real(x), imag(x))
	fmt.Println(complex(math.Inf(1), 0)*complex(0, 1))
}
