package main

import (
	"fmt"
	"math"
)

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
	zeroParts()
	negated(1+2i, 1+2i, 1+2i)
	converted(1+2i, 1+2i)
}

const typedHalf complex128 = 0.5
const narrowHalf complex64 = 0.5
const ownHalf C = 0.5

// negated reads a negated constant of a complex type as an operand, and constants of a complex type that call max or min.
func negated(z complex128, w complex64, c C) {
	fmt.Println(-typedHalf*z, z*-typedHalf, z/-typedHalf, z - -typedHalf, -typedHalf*z*-typedHalf, z == -typedHalf*z)
	fmt.Println(-complex128(0.5)*z, -complex(0.5, 0)*z, -(1+0i)*z, -2i*z, - -typedHalf*z)
	fmt.Println(-narrowHalf*w, w - -narrowHalf, -ownHalf*c, c - -ownHalf, -C(2i)*c)
	var own any = -C(0.5)
	fmt.Printf("%T %v %T %T\n", own, own, -ownHalf, -C(2i))

	h := complex(max(narrowParts, 1)/2, 0)
	list := []any{complex64(max(narrowParts, 1)), -complex(min(1.5, 3), 0), C(complex(min(narrowParts, 3), 0)), h}
	var slot complex64 = max(1.5, 2)
	for _, x := range list {
		fmt.Printf("%T %v ", x, x)
	}
	fmt.Println(slot, z*complex(max(1.5, 1), 0))
}

const count uint8 = 9
const tenth = 0.1

// converted has constants that go from a real type to a complex one and back, and folds whose type only a conversion says.
func converted(z complex128, c C) {
	fmt.Println(complex128(count), complex128(count)*z, float32(complex64(0.5)), int8(complex128(count))+1, C(count)-c)
	for _, x := range []any{C(n) * 2i, 2i * ownHalf, C(count), C6(count), count + 1 + 0i} {
		fmt.Printf("%T %v ", x, x)
	}
	fmt.Println()
	fmt.Println(c*complex(2, 1), c == complex(half, n), z- -(0.1*0.1), z+tenth*3, z*(tenth+0.2), complex64(z)+tenth*3)
	c *= complex(2, 1)
	fmt.Println(c, z/(-2*(n/3)), complex64(z)-+(2i))
}

const narrowParts float32 = 1.5

// A real constant has an imaginary part, which is zero, and the zero counts: it gives a sum or a difference its sign, and
// beside an infinity a product with it is not a number.
func zeroParts() {
	for _, z := range []complex128{complex(-2.5, math.Copysign(0, -1)), 1, -1i, complex(math.Inf(1), 1)} {
		fmt.Println(z*3, -2*z, z+3, 1+z, z-3, 3-z, z/2, 2/z, z*(1+n), z*n)
		w, a := z, []complex128{z}
		w *= 2
		w += 1
		a[0] *= 1.5
		a[0] -= 1
		c, x := C(z), complex64(z)
		fmt.Println(w, a[0], c*3, 3-c, c+1, x*3, 3-x, x+1)
	}
}
