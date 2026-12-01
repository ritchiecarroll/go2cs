package main

import (
	"fmt"
	"math"
)

// S4: a named untyped complex constant reaches an interface as complex128, its default type.
const cplx = 2 + 3i
const ifloat = 1.5
const iint = 7
const irune = 'q'

type C128 complex128
type C64 complex64

func show(v any) { fmt.Printf("%v %T\n", v, v) }

func untypedComplexBoxing() {
	fmt.Println("== S4")
	fmt.Println(cplx, -cplx, cplx*2)
	fmt.Printf("%v %T\n", cplx, cplx)
	show(cplx)
	var a any = cplx
	fmt.Println(a)
	fmt.Println([]any{cplx, 1i}, map[string]any{"c": cplx})
	// near misses: the other untyped kinds, a complex literal, a typed complex constant
	show(ifloat)
	show(iint)
	show(irune)
	show(4 - 1i)
	const typed complex64 = 1 + 1i
	show(typed)
}

// S5: complex division follows Go's runtime complex128div, including the C99 infinity correction.
func complexDivision() {
	fmt.Println("== S5")
	var z complex128
	one, i, oneI := complex(1, 0), complex(0, 1), complex(1, 1)
	inf := complex(math.Inf(1), 0)
	fmt.Println(one/z, i/z, oneI/z, z/z)
	fmt.Println(inf/one, one/inf, complex(math.NaN(), 0)/z)
	// near miss: an ordinary finite quotient, and a divisor whose parts have equal magnitude
	fmt.Println(complex(2, 4)/complex(1, 1), complex(3, 4)/complex(1, 2), complex(1e300, 1e300)/complex(1e300, 1e300))
	var z64 complex64
	fmt.Println(complex64(one)/z64, complex64(oneI)/complex64(complex(1, 2)))
	var nz C128
	fmt.Println(C128(one)/nz, C64(one)/C64(z64), C128(complex(2, 4))/C128(oneI))
	x := one
	x /= z
	s := []complex128{one, i}
	s[1] /= z
	m := map[string]complex128{"k": oneI}
	m["k"] /= z
	p := &s[0]
	*p /= complex(2, 0)
	nx := C128(one)
	nx /= nz
	fmt.Println(x, s, m["k"], nx)
}

// S6: an untyped float constant is exact: -0.0 is 0, and constant comparisons are exact.
func exactFloatConstants() {
	fmt.Println("== S6")
	x := -0.0
	fmt.Println(x, 1/x > 0, math.Signbit(x))
	const negz = -0.0
	var y float64 = -0.0
	fmt.Println(negz, y, math.Signbit(negz), math.Signbit(y), min(0.0, -0.0), max(-0.0, 0.0))
	z := -0.0 * 1
	fmt.Println(z, math.Signbit(z), 1/(-0.0*2+x) > 0)
	fmt.Println(0.1+0.2 == 0.3, 4.9e-324 == 5e-324, 0.3 != 0.1+0.2, 1e-320 < 1e-320+1e-330)
	const third = 1.0 / 3
	fmt.Println(third+third+third == 1, third*3 == 1)
	fmt.Printf("%#v %v\n", -0.0, -0i)
	// near misses: a run-time negative zero keeps its sign, a nonzero negative literal is unchanged,
	// and a float32 constant comparison C# already answers as Go does
	n := math.Copysign(0, -1)
	fmt.Println(n, math.Signbit(n), -1.5, float32(0.1) == float32(0.1), 1.5 < 2)
}

// S6, complex: a negated complex constant with a zero part keeps Go's positive zero.
const negImag = -3.5i

func negatedComplexConstants() {
	fmt.Println("== S6 complex")
	var c64 complex64 = -1.5i
	c := -3.5i
	fmt.Println(-3.5i, -(1 + 0i), negImag, c64, c, real(c) == 0)
	// near misses: a nonzero real part, complex() at run time, and an integer negated into a complex type
	var nc C128 = -1
	fmt.Println(2.25-0.75i, complex(0, -2), nc)
}

func main() {
	untypedComplexBoxing()
	complexDivision()
	exactFloatConstants()
	negatedComplexConstants()
}
