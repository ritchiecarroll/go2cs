package main

import "fmt"

const magic = 1 + 2i
const half = 0.5
const other = complex(1, 2)
const n = 2
const big = 1 << 70

type C complex128
type C6 complex64
type S struct{ z complex128 }

func get() C { return 3 }

// An untyped constant beside a complex value takes the type of that value, in an operator, a compound assignment and a
// case label.
func main() {
	x := complex(1, 2)
	var y complex64 = 2
	var c C = 0.5
	var d C6 = 2
	fmt.Println(x == half, half == x, x != n, y == half, y == n, c == half, c == n, d == n, n != d, c == 1, d == 0.5)
	fmt.Println(x*half, x+n, n/x, y*half, y-n, c*half, c+n, d/n, half*d, c+1, 2*d, x*big, c*big)
	fmt.Println(x == magic*magic, x*(magic+1), c == magic*2, c*(magic+n), get() == 3, get()*2i)
	x += half
	x -= n
	c += n
	c *= half
	d -= 1
	s := &S{magic}
	s.z += magic
	s.z *= half
	a := []C{magic, 2}
	a[0] += magic
	a[1] /= 2i
	m := map[string]C6{"k": 1i}
	m["k"] *= magic
	m["q"] += magic
	fmt.Println(x, c, d, s.z, a, m["k"], m["q"])
	switch c {
	case magic, half:
		fmt.Println("magic or half")
	case 1i:
		fmt.Println("i")
	case 1.25:
		fmt.Println("yes")
	}
	switch z := s.z; {
	case z == magic:
		fmt.Println("same")
	}
	switch get() {
	case magic:
		fallthrough
	case 3:
		fmt.Println("three")
	}
	switch magic {
	case other:
		fmt.Println("other")
	}
	const typed C = 2i
	fmt.Println(c == typed, typed*c, typed+magic, x == complex128(typed), complex(half, n) == x)
	c = -magic
	x = -x + magic
	fmt.Println(c == -magic, x, c-(-magic), real(c)*half)
	var f float64 = 2
	fmt.Println(complex(f, half)*magic == magic, x == 0, c != 0)
	defer func(z C) { fmt.Println(z == magic) }(magic)
	c++
	fmt.Println(c)
}
