package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }
type Number interface{ ~int | ~float64 }
type Mixed interface{ Number | Cplx }

type MyC complex128

const one = 1

func viaVar[T Cplx](v T) bool    { var o T = 1; return v == o }
func viaVarN[T Number](v T) bool { var o T = 1; return v == o }
func viaVarM[T Mixed](v T) bool  { var o T = 1; return v == o }
func named[T Cplx](v T) bool     { var o T = one; return v == o }
func sum[T Cplx](xs []T) T {
	var total T = 0
	for _, x := range xs {
		total += x
	}
	return total
}
func two[T Cplx]() (T, T) {
	var a, b T = 1, 2i
	return a, b
}
func declOnly[T Cplx](v T) bool { var o T; return v == o }

func main() {
	fmt.Println(viaVar(complex128(1)), viaVar(MyC(1)), viaVarN(1), viaVarN(1.0), viaVarM(1), viaVarM(complex128(1)), named(MyC(1)))
	fmt.Println(sum([]complex128{1, 2i}), declOnly(complex64(0)))
	fmt.Println(two[complex128]())
}
