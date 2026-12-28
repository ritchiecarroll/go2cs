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

// S5, generic: a type parameter whose type set holds complex128 divides as Go's runtime does.
func div[T ~complex64 | ~complex128](a, b T) T { return a / b }

func div128[T complex128](a, b T) T {
	q := a
	q /= b
	return q
}

// divTargets divides targets that are evaluated once: an index by a call, a pointer and a map's element by a call.
func divTargets[T ~complex64 | ~complex128](a, b T) (int, []T) {
	calls := 0
	next := func() int { calls++; return calls - 1 }

	xs := []T{a, a, a}
	xs[next()] /= b
	xs[next()] /= b

	p := &xs[2]
	*p /= b

	m := map[int]T{2: a}
	m[next()] /= b

	return calls, append(xs, m[2])
}

// S6, declarations: a `:=` of a float or complex constant expression that names an untyped constant takes the
// default type, and its value is Go's exact constant rounded once.
const a1 = 0.1
const b2 = 0.2

func constantDeclarations() {
	fmt.Println("== S6 declarations")
	tau := 2 * math.Pi
	fmt.Printf("%v %T\n", tau, tau)
	var i any = tau
	_, ok := i.(float64)
	tau++
	best := -math.MaxFloat64
	fmt.Printf("%v %T\n", best, best)
	g := a1 + b2
	fmt.Println(ok, tau, g, g == 0.3, a1+b2 == 0.3)
	var w float64 = -0
	fmt.Println(w, math.Signbit(w), 1/w > 0)
	for k := iint * 0.5; k < 5; k++ {
		fmt.Print(k, " ")
	}
	fmt.Println()
	if q := ifloat * 2; q > 2 {
		fmt.Printf("%v %T\n", q, q)
	}
	c := cplx * 2
	fmt.Printf("%v %T\n", c, c)
	var z complex128
	fmt.Println(div(complex(1, 0), z), div(complex64(complex(1, 1)), complex64(z)), div(C128(complex(1, 0)), C128(z)), div128(complex(1, 0), z))
	fmt.Println(divTargets(complex(1, 0), z))
	fmt.Println(divTargets(complex64(complex(1, 1)), complex64(z)))
	fmt.Println(divTargets(C128(complex(1, 0)), C128(z)))
	fmt.Println(divTargets(complex(2, 4), complex(1, 1)))
	// a bare named constant in a tuple declaration takes the default type too; near misses: a literal-only
	// expression and an ordinary generic quotient
	pi, lit := math.Pi, 2*1.5
	fmt.Printf("%v %T %v %T %v\n", pi, pi, lit, lit, div(complex(2, 4), complex(1, 1)))
}

// S6, positions: a float constant expression that names an untyped constant is Go's exact value rounded once in
// every position, not only on a `:=`.
type holder struct{ x float64 }

func take(f float64) float64 { return f }

func ret() float64 { return a1 + b2 }

func constantPositions() {
	fmt.Println("== S6 positions")
	var h = a1 + b2
	var h2 float64 = a1 + b2
	var h3 float64
	h3 = a1 + b2
	var i interface{} = a1 + b2
	s := holder{x: a1 + b2}
	sl := []float64{a1 + b2}
	m := map[string]float64{"k": a1 + b2}
	fmt.Println(h, h == 0.3, h2, h3, i, s.x, sl[0], m["k"], take(a1+b2), ret())
	var f32 float32 = a1 + b2
	fmt.Println(a1+b2, math.Ln2/math.Ln10, f32)
	// near misses: a constant declaration and an operand beside a variable were already exact
	const sum = a1 + b2
	v := 2.0
	fmt.Println(sum, v*(a1+b2))
}

// S6, named and signed: a folded constant of a named float type keeps the type, and a sign over a computed
// constant folds whole.
type Radians float64

func (r Radians) String() string { return fmt.Sprintf("%.3frad", float64(r)) }

func namedAndSigned() {
	fmt.Println("== S6 named and signed")
	fmt.Println(Radians(math.Pi)/2, Radians(math.Pi)*a1)
	fmt.Printf("%T %v\n", Radians(math.Pi)/2, []any{Radians(180) / math.Pi})
	const n3 = 3
	fmt.Printf("%T %v\n", n3*Radians(1.5), n3*Radians(1.5))
	fmt.Println(-(a1 + b2), take(-(a1 + b2)), +(a1 + b2), -(-(a1 + b2)))
	var y float64 = -(a1 + b2)
	fmt.Println(y, y == -0.3)
	// near misses: a typed constant sum steps in float64 in Go too, a sign over a bare constant is exact, and a
	// conversion of a constant wider than 64 bits rounds once, so its quotient keeps its form
	const tf, tg float64 = 0.1, 0.2
	const big = 1<<70 + 1
	fmt.Println(tf+tg, -math.MaxFloat64, float64(big)/3)
}

func main() {
	untypedComplexBoxing()
	complexDivision()
	exactFloatConstants()
	negatedComplexConstants()
	constantDeclarations()
	constantPositions()
	namedAndSigned()
}
