// Conversions out of a complex type parameter.
package main

import (
	"fmt"
	"math/cmplx"
)

type Cplx interface{ ~complex64 | ~complex128 }
type C64 complex64
type C128 complex128
type Num interface {
	~int | ~float32 | ~float64 | Cplx
}

func wide[T Cplx](v T) complex128    { return complex128(v) }
func narrow[T Cplx](v T) complex64   { return complex64(v) }
func named[T Cplx](v T) (C64, C128)  { return C64(v), C128(v) }
func re[T Cplx](v T) float64         { return real(complex128(v)) }
func im[T Cplx](v T) float64         { return imag(complex128(v)) }
func abs[T Cplx](v T) float64        { return cmplx.Abs(complex128(v)) }
func back[T Cplx](v complex128) T    { return T(v) }
func back64[T Cplx](v complex64) T   { return T(v) }
func fromNamed[T Cplx](v C128) T     { return T(v) }
func across[A, B Cplx](v A) B        { return B(v) }
func same[T Cplx](v T) T             { return T(v) }
func scale[T Cplx](v T, f float64) T { return T(complex128(v) * complex(f, 0)) }
func only64[T ~complex64](v T) (complex64, complex128) {
	return complex64(v), complex128(v)
}
func only128[T ~complex128](v T) complex128 { return complex128(v) }
func sum[T Cplx](vs ...T) complex128 {
	var s complex128
	for _, v := range vs {
		s += complex128(v)
	}
	return s
}
func boxed[T Cplx](v T) any        { return complex128(v) }
func parts[T Cplx](v T) complex128 { c := complex128(v); return complex(imag(c), real(c)) }
func realOf[T Cplx](v T) bool      { return complex128(v) == complex128(v*1) }

func main() {
	a, b := complex64(1.1+2.2i), 3.3-4.4i
	fmt.Println(wide(a), wide(b), wide(C64(a)), wide(C128(b)))
	fmt.Println(narrow(a), narrow(b), narrow(C64(a)), narrow(C128(b)))
	fmt.Println(named(a))
	fmt.Println(named(C128(b)))
	fmt.Println(re(a), im(b), abs(C64(3+4i)))
	fmt.Println(back[complex64](b), back[C64](b), back[complex128](b), back[C128](b))
	fmt.Println(back64[complex64](a), back64[C128](a), fromNamed[complex64](C128(b)), fromNamed[C64](C128(b)))
	fmt.Println(across[complex64, C128](a), across[C128, complex64](C128(b)), same(C64(a)))
	fmt.Println(scale(C64(a), 2), scale(b, 0.5))
	fmt.Println(only64(C64(a)))
	fmt.Println(only128(C128(b)), sum(a, a), sum(C128(b), 1, 2i), parts(C64(a)), realOf(b))
	fmt.Printf("%T %T %T\n", boxed(a), back[C64](b), across[complex64, C128](a))
}
