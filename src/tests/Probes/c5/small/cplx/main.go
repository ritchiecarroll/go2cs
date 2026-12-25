package main

import "fmt"

const magic = 1 + 2i
const real2 = 2 + 0i

type C complex128
type C6 complex64

func main() {
	x := complex(1, 2)
	var y complex64 = complex(1, 2)
	var c C = magic
	var d C6 = magic
	fmt.Println(x == magic, magic != x, x == 1+2i, x == 2, x != 0, x == 'a', x == 1.5)
	fmt.Println(y == magic, magic != y, y == 1+2i, y == 2, y != 0)
	fmt.Println(c == magic, magic != c, c == 1+2i, c == 2, d == magic, magic != d, d == 1i)
	fmt.Println(x+magic, magic-x, x*magic, x/magic, x*2i, 1i*x, -x, x+real2)
	fmt.Println(y+magic, magic-y, y*magic, y/magic, y*2i, 1i*y, -y)
	fmt.Println(c+magic, magic-c, c*magic, c/magic, c*2i, d+magic, 1i*d)
	x += magic
	x *= 2i
	y -= magic
	y /= 1i
	c += magic
	d *= 1i
	fmt.Println(x, y, c, d)
	const k = magic * magic
	fmt.Println(k == magic, k, magic == real2, real(magic), imag(magic))
	switch x {
	case magic:
		fmt.Println("magic")
	case -8 + 4i:
		fmt.Println("other")
	default:
		fmt.Println("default")
	}
	m := map[complex128]int{magic: 1, 2i: 2}
	fmt.Println(m[magic], m[2i])
	var a any = x
	fmt.Println(a == magic, a == complex128(magic))
}
