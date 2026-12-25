package main

import "fmt"

func mod[T any](x T, f func(*T)) T {
	f(&x)
	return x
}

func id[T any](x T) T { return x }

type Box[T any] struct{ V T }

func main() {
	a := [2]int{1, 2}
	b := mod(a, func(p *[2]int) { p[0] = 9 })
	fmt.Println(a, b)
	c := id(a)
	c[1] = 8
	fmt.Println(a, c)
	bx := Box[[2]int]{a}
	a[0] = 7
	fmt.Println(bx, a)
	by := bx
	by.V[1] = 6
	fmt.Println(bx, by)
	s := []Box[[2]int]{bx}
	e := s[0]
	e.V[0] = 5
	fmt.Println(s[0], e)
}
