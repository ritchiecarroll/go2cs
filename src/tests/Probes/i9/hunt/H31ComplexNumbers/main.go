package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

func main() {
	a := complex(1, 2)
	b := 3 - 4i
	fmt.Println(a+b, a*b, a/b, real(a*b), imag(a/b))
	var c64 complex64 = complex64(a)
	fmt.Println(c64, c64*c64)
	fmt.Printf("%v %.2f %T %T\n", a, b, a, c64)
	fmt.Println(cmplx.Abs(b), a == complex(1, 2))
	n := complex(math.NaN(), 0)
	fmt.Println(n == n, cmplx.IsNaN(n))
	fmt.Println(complex(math.Inf(1), 0), -a)
	var z complex128
	fmt.Println(z, 1/z)
}
