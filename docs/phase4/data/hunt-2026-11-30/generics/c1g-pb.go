package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }
type Mixed interface{ ~int | Cplx }

type Box[T Cplx] struct{ V T }

func (b Box[T]) IsOne() bool { var o T = 1; return b.V == o }

func inLit[T Cplx](v T) bool {
	f := func() bool { var o T = 0; return v == o }
	return f()
}

func mixed[T Mixed](v T) bool { var o T = 3; return v == o }

func paren[T Cplx](v T) bool { var o T = (1 + 2i); return v == o }

func main() {
	fmt.Println(Box[complex128]{V: 1}.IsOne(), inLit(complex64(0)), mixed(3), paren(complex(1, 2)))
}
