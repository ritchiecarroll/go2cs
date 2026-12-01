package main

import (
	"fmt"
	"math"
)

type C complex128
type F float64

const a1 = 0.1
const b2 = 0.2
const big = 1 << 62

type Cplx interface{ ~complex64 | ~complex128 }
type Num interface{ ~float64 | Cplx }

func div[T Cplx](a, b T) T { return a / b }

func divAssign[T Cplx](a, b T) T {
	a /= b
	return a
}

func divElem[T Cplx](xs []T, b T) T {
	xs[0] /= b
	return xs[0]
}

func divNum[T Num](a, b T) T { return a / b }

func inc[T Cplx](a T) T {
	a++
	return a
}

func named(a, b C) C { return a / b }

func main() {
	fmt.Println(div(complex(1, 0), complex(0, 0)))
	fmt.Println(div(complex64(complex(1, 0)), complex64(0)))
	fmt.Println(div(C(complex(1, 0)), C(0)))
	fmt.Println(divAssign(complex(1, 0), complex(0, 0)))
	fmt.Println(divElem([]complex128{complex(1, 0)}, 0))
	fmt.Println(divNum(complex(1, 0), complex(0, 0)))
	fmt.Println(named(C(complex(1, 0)), C(0)))
	fmt.Println(inc(complex64(1)), inc(complex(1, 2)))

	var w float64 = -0
	var w2 float32 = -0
	var w3 F = -0
	var w4 = -0.0
	var w5 complex128 = -0
	fmt.Println(1/w, 1/w2, 1/w3, 1/w4, w5, math.Signbit(w))

	tau := 2 * math.Pi
	best := -math.MaxFloat64
	g := a1 + b2
	pi, lit := math.Pi, 2*1.5
	var h = a1 + b2
	k := a1 * 3
	var any1 interface{} = a1 + b2
	f32 := float32(a1 + b2)
	n := big / 3.0
	c := a1 + 1i
	tau++
	fmt.Println(tau, best, g, pi, lit, h, k, any1, f32, n, c)
	fmt.Printf("%T %T %T %T %T %T\n", tau, g, pi, k, n, c)
	x := 3
	y := a1 * float64(x)
	z := math.Pi / 2
	s, t := math.Sqrt2*math.Sqrt2, -math.Pi
	fmt.Println(y, z, s, t)
}
