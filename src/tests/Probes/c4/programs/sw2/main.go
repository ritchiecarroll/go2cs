package main

import "fmt"

type Arr interface{ ~[3]int }

type D3 [3]int

type S[E any] struct {
	a [3]E
	n int
}

type B[E any] [3]E

type R struct{ a [3]int }

func pick[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}

func loop[P Arr](s []P, y P) (r P) {
	for _, q := range s {
		o := pick(true, y, y)
		o, q = q, o
		r = q
	}
	return
}

func line[P Arr](q, y P) (r P) {
	o := pick(true, y, y)
	o, q = q, o
	r = q
	return
}

func ret[P Arr](q P, mk func() P) P {
	o := mk()
	o, q = q, o
	return q
}

func retOther[P Arr](q P, mk func() P) P {
	o := mk()
	q, o = o, q
	return q
}

func three[P Arr](q P, mk func() P) (P, P) {
	o := mk()
	t := mk()
	o, t, q = q, o, t
	return q, t
}

func fromVar[P Arr](q, y P) P {
	o := y
	o, q = q, o
	return q
}

func elem[P Arr](s []P, mk func() P) []P {
	o := mk()
	o, s[0] = s[0], o
	return s
}

func rotate[P Arr](s []P) P {
	prev := s[len(s)-1]
	for i := range s {
		prev, s[i] = s[i], prev
	}
	return s[0]
}

func strukt[E any](q S[E], mk func() S[E]) S[E] {
	o := mk()
	o, q = q, o
	return q
}

func named[E any](q B[E], mk func() B[E]) B[E] {
	o := mk()
	o, q = q, o
	return q
}

func raw[E any](q [3]E, mk func() [3]E) [3]E {
	o := mk()
	o, q = q, o
	return q
}

func plainT[T any](q T, mk func() T) T {
	o := mk()
	o, q = q, o
	return q
}

func array(q [3]int, mk func() [3]int) [3]int {
	o := mk()
	o, q = q, o
	return q
}

func record(q R, mk func() R) R {
	o := mk()
	o, q = q, o
	return q
}

func defined(q D3, mk func() D3) D3 {
	o := mk()
	o, q = q, o
	return q
}

func all[P Arr](x, y, z P) {
	mk := func() P { return y }
	fmt.Println("loop", loop([]P{x, z}, y))
	fmt.Println("line", line(x, y))
	fmt.Println("ret", ret(x, mk))
	fmt.Println("retOther", retOther(x, mk))
	fmt.Println(three(x, mk))
	fmt.Println("fromVar", fromVar(x, y))
	fmt.Println("elem", elem([]P{x, z}, mk))
	fmt.Println("rotate", rotate([]P{x, y, z}))
	fmt.Println("plainT", plainT(x, mk))
	fmt.Println(x, y, z)
}

func main() {
	all([3]int{1}, [3]int{2}, [3]int{3})
	all(D3{1}, D3{2}, D3{3})
	fmt.Println("strukt", strukt(S[int]{n: 1}, func() S[int] { return S[int]{n: 2} }))
	fmt.Println("named", named(B[int]{1}, func() B[int] { return B[int]{2} }))
	fmt.Println("raw", raw([3]int{1}, func() [3]int { return [3]int{2} }))
	fmt.Println("plainT", plainT(S[int]{n: 1}, func() S[int] { return S[int]{n: 2} }))
	fmt.Println("array", array([3]int{1}, func() [3]int { return [3]int{2} }))
	fmt.Println("record", record(R{[3]int{1}}, func() R { return R{[3]int{2}} }))
	fmt.Println("defined", defined(D3{1}, func() D3 { return D3{2} }))
}
