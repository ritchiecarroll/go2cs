package main

import "fmt"

const j = 2i

type phase complex64

func main() {
	if j != 2i {
		fmt.Println("no")
	}
	if j*j != -4 {
		fmt.Println("no")
	}
	const a, b = 1 + 2i, 1 - 2i
	fmt.Println(a == b, a != b, a+b == 2, a*b, 2i == j, j == 2, a == 1+2i)
	x := complex(1, 2)
	fmt.Println(x == a, x != b, a == x, a != x, x*a, x+j, j-x, x == a+b, a*b == x)
	y := complex64(x)
	fmt.Println(y == a, a != y, y == j, y+j, a*y)
	z := phase(y)
	fmt.Println(z == a, a != z, z*j)
	f := 2.0
	fmt.Println(complex(f, 0) == j, real(x) == real(a))
	var e any = x
	fmt.Println(e == a, a == e, e != j)
	switch x {
	case j, a:
		fmt.Println("a")
	}
	m := map[complex128]int{a: 1, j: 2}
	fmt.Println(m[a], m[2i], len(m))
}
