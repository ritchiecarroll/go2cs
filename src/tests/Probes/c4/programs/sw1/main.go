package main

import "fmt"

type Arr interface{ ~[3]int }

type D3 [3]int

type S[E any] struct {
	a [3]E
	n int
}

type B[E any] [3]E

func pick[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}

func swapCall[P Arr](s []P, y P) (P, P) {
	a := s[0]
	b := pick(true, y, y)
	b, a = a, b
	return a, b
}

func swapVar[P Arr](x, y P) (P, P) {
	a, b := x, y
	a, b = b, a
	return a, b
}

func swapOther[P Arr](x, y P) (P, P) {
	a := x
	b := y
	b, a = a, b
	return a, b
}

func swapParam[P Arr](x, y P) (P, P) {
	x, y = y, x
	return x, y
}

func swapRange[P Arr](s []P, y P) (r []P) {
	for _, q := range s {
		o := pick(true, y, y)
		o, q = q, o
		r = append(r, q, o)
	}
	return
}

func swapRangeOther[P Arr](s []P, y P) (r []P) {
	for _, q := range s {
		o := pick(true, y, y)
		q, o = o, q
		r = append(r, q, o)
	}
	return
}

func swapElem[P Arr](s []P) []P {
	s[0], s[1] = s[1], s[0]
	return s
}

func swapThree[P Arr](x, y, z P) (P, P, P) {
	a, b, c := x, y, pick(true, z, z)
	a, b, c = c, a, b
	return a, b, c
}

func swapLast[P Arr](x P, mk func() P) (P, P) {
	b := mk()
	a := x
	b, a = a, b
	return a, b
}

func swapStruct[E any](x S[E], mk func() S[E]) (S[E], S[E]) {
	b := mk()
	a := x
	b, a = a, b
	return a, b
}

func swapNamed[E any](x B[E], mk func() B[E]) (B[E], B[E]) {
	b := mk()
	a := x
	b, a = a, b
	return a, b
}

func swapT[T any](x T, mk func() T) (T, T) {
	b := mk()
	a := x
	b, a = a, b
	return a, b
}

func swapRaw[E any](x [3]E, mk func() [3]E) ([3]E, [3]E) {
	b := mk()
	a := x
	b, a = a, b
	return a, b
}

func swapPlain(x [3]int, mk func() [3]int) ([3]int, [3]int) {
	b := mk()
	a := x
	b, a = a, b
	return a, b
}

func all[P Arr](x, y, z P) {
	fmt.Println(swapCall([]P{x}, y))
	fmt.Println(swapVar(x, y))
	fmt.Println(swapOther(x, y))
	fmt.Println(swapParam(x, y))
	fmt.Println(swapRange([]P{x, z}, y))
	fmt.Println(swapRangeOther([]P{x, z}, y))
	fmt.Println(swapElem([]P{x, y}))
	fmt.Println(swapThree(x, y, z))
	fmt.Println(swapLast(x, func() P { return y }))
	fmt.Println(swapT(x, func() P { return y }))
	fmt.Println(x, y, z)
}

func main() {
	all([3]int{1}, [3]int{2}, [3]int{3})
	all(D3{1}, D3{2}, D3{3})
	fmt.Println(swapStruct(S[int]{n: 1}, func() S[int] { return S[int]{n: 2} }))
	fmt.Println(swapNamed(B[int]{1}, func() B[int] { return B[int]{2} }))
	fmt.Println(swapRaw([3]int{1}, func() [3]int { return [3]int{2} }))
	fmt.Println(swapT(S[int]{n: 1}, func() S[int] { return S[int]{n: 2} }))
	fmt.Println(swapPlain([3]int{1}, func() [3]int { return [3]int{2} }))
}
