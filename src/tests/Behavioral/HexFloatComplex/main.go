// A float literal C# has no syntax for, hexadecimal (`0x1p-2`) or with a bare trailing dot (`2.`), where Go wants a
// complex value.
package main

import "fmt"

type wave complex128
type small complex64

type sample struct {
	c complex128
	s complex64
	w wave
}

const (
	half         = 0x1p-1
	typed  wave  = 0x1p-3
	narrow small = 0x1.8p1
	folded       = 0x1p-2 + 1i
)

var global complex128 = 0x1p-2

func echo(c complex128) complex128 { return c }

func classify(c complex128) string {
	switch c {
	case 0x1p-2:
		return "quarter"
	case -0x1p-2, 0x1p4:
		return "negative quarter or sixteen"
	case 0x1p-2 + 1i:
		return "sum"
	}
	return "other"
}

func give() (complex64, wave) { return 0x1p-2, -0x1p+2 }

func main() {
	var a complex128 = 0x1p-2
	var b complex64 = 0x1p-2
	var w wave = 0x1.8p0
	var s small = 0x.8p0
	fmt.Println(a, b, w, s, global)

	var dot complex128 = 2.
	var dot64 complex64 = 1.e2
	dots := []complex128{1., -3., 2. + 1i}
	fmt.Println(dot, dot64, dots, dot == 2., dot*3., wave(4.))

	n := complex128(-0x1p-2)
	sum := 0x1p-2 + 1i
	var mixed complex64 = 0x1p-2 - 0x1p1i
	fmt.Println(n, sum, mixed, half, typed, narrow, folded)

	fmt.Println(a == 0x1p-2, 0x1p-2 == a, a != -0x1p-2, b == 0x1p-2, w == 0x1.8p0, a+0x1p-2, 0x1p1*a, -a-0x1p0, w/0x1p1)
	fmt.Println(classify(0x1p-2), classify(-0x1p-2), classify(16), classify(sum), classify(0))
	fmt.Println(complex(0x1p-2, 0x1p1), complex(a0(), 0x1p-1), real(a), complex64(0x1p-2), wave(0x1p3))

	v := sample{c: 0x1p-2, s: 0x1p-4, w: 0x1p5}
	v.c += 0x1p-2
	v.s = 0x1p-5
	v.w *= 0x1p-1
	fmt.Println(v, echo(0x1p-6), sample{0x1p0, (0x1p1), 0x1p2})

	list := []complex128{0x1p-2, 1, 0x1_0p-4, 0x10, 0x1p-1i}
	list = append(list, 0x1p-7)
	m := map[complex128]complex64{0x1p-2: 0x1p-3}
	m[0x1p-3] = 0x1p-1
	fmt.Println(list, m[0x1p-2], m[0x1p-3], len(m), [2]wave{1: 0x1p1})
	fmt.Println(give())

	var any1 any = complex128(0x1p-2)
	ch := make(chan complex128, 1)
	ch <- 0x1p-9
	fmt.Println(any1 == any(a), <-ch)
}

func a0() float64 { return 0x1p-2 }
