package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }
type Number interface{ ~int | ~float64 }
type Mixed interface{ Number | Cplx }

type MyC complex128

const one = 1

type P[T Cplx] struct{ x T }

func eq[T comparable](a, b T) bool { return a == b }

func conv[T Cplx](v T) bool   { return v == T(1) }
func viaVar[T Cplx](v T) bool { var o T = 1; return v == o }
func ret[T Cplx]() T          { return 1 }
func short[T Cplx]() T        { x := T(2); return x }
func assign[T Cplx](v T) T    { v = 3; return v }
func lit[T Cplx]() []T        { return []T{1, 2i} }
func key[T Cplx]() int        { m := map[T]int{1: 5}; var o T = 1; return m[o] }
func helper[T Cplx](v T) bool { return eq(v, 1) }
func field[T Cplx]() P[T]     { return P[T]{x: 1} }
func send[T Cplx]() T         { ch := make(chan T, 1); ch <- 1; return <-ch }
func app[T Cplx](xs []T) []T  { return append(xs, 1) }
func caseConv[T Cplx](v T) int {
	switch v {
	case T(1):
		return 1
	}
	return 0
}
func mixedConv[T Mixed](v T) bool { return v == T(1) }
func mixedRet[T Mixed]() T        { return 1 }
func idx[T Cplx](xs []T) bool     { return xs[0] == xs[1] }
func named[T Cplx](v T) bool      { var o T = one; return v == o }

func main() {
	fmt.Println(conv(complex128(1)), conv(MyC(1)), conv(complex64(2)))
	fmt.Println(viaVar(complex128(1)), ret[complex128](), ret[MyC](), short[complex64](), assign(complex128(0)))
	fmt.Println(lit[complex128](), key[complex128](), helper(complex128(1)), field[complex128](), send[complex128](), app([]complex128{}))
	fmt.Println(caseConv(complex128(1)), mixedConv(1), mixedConv(1.0), mixedConv(complex128(1)), mixedRet[int](), mixedRet[complex128]())
	fmt.Println(idx([]complex128{1, 1}), named(MyC(1)))
}
