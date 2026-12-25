package main

import "fmt"

const c = 1.0/3 + 2i/3

type U struct{ a, _, b int }

func show(x any) { fmt.Printf("%T %v\n", x, x) }

func main() {
	fmt.Println(real(c), imag(c), real(1.0/3+0i))
	show(real(c))
	show(imag(2i))
	show(real('a'))
	x := real(c)
	y := imag(c) * 3
	show(x)
	show(y)
	z := 2.0 * real(c)
	show(z)
	s := []any{real(c), imag(c)}
	fmt.Println(s)
	var f float32 = real(c)
	show(f)
	v := complex(1.0/3, 2)
	show(v)
	show(real(v))
	u, w := U{1, 2, 3}, U{1, 9, 3}
	fmt.Println(u == w, any(u) == any(w), len(map[U]int{u: 1, w: 2}))
}
