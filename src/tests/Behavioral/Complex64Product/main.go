// The product of two complex64 values. Go computes it in float64 and rounds each part once, so the last digit, and whether
// a part overflows, are not those of float32 steps.
package main

import (
	"fmt"
	"math"
)

type phase complex64

func product[T complex64 | complex128 | phase](a, b T) T { return a * b }

func bits(z complex64) string {
	return fmt.Sprintf("%08x %08x", math.Float32bits(real(z)), math.Float32bits(imag(z)))
}

func main() {
	// Parts that nearly cancel, and parts whose products pass the largest float32.
	a, b := complex64(complex(0.1, 0.7)), complex64(complex(0.7, 0.1))
	fmt.Println(a*b, bits(a*b))
	c, d := complex64(complex(1e30, 1e30)), complex64(complex(1e10, 1e10))
	fmt.Println(c*d, d*c)

	// The usual steps of a rotation: thirty turns by the thirtieth root of one.
	step := complex64(complex(math.Cos(2*math.Pi/30), math.Sin(2*math.Pi/30)))
	z := complex64(1)
	for range 30 {
		z *= step
	}
	fmt.Println(z, bits(z))

	// A defined type, a type parameter, a slice element and a field.
	p := phase(a) * phase(b)
	fmt.Println(p, product(a, b), product(phase(a), phase(b)), product(complex128(a), complex128(b)))
	s := []complex64{a, b}
	s[0] *= s[1]
	v := struct{ z complex64 }{b}
	v.z *= a
	fmt.Println(s[0], v.z, a*2, 2i*b, -a*b)

	// Zeros keep their sign, and an infinity and a NaN go through.
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	fmt.Println(complex(0, -imag(a))*0, complex(inf, 1)*complex(1, 0), complex(nan, 1)*complex64(1i))

	// Many values, as one sum of their bits.
	var sum, seed uint32 = 0, 2463534242
	next := func() float32 {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return float32(int32(seed)) / (1 << 20)
	}
	for range 100000 {
		r := complex(next(), next()) * complex(next(), next())
		sum = sum*31 + math.Float32bits(real(r))
		sum = sum*31 + math.Float32bits(imag(r))
	}
	fmt.Printf("%08x\n", sum)
}
