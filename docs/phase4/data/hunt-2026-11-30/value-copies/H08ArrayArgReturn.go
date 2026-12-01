package main

import "fmt"

type S struct{ A [3]int }

func modA(a [3]int) [3]int { a[0] = 100; return a }
func modS(s S) S          { s.A[1] = 200; return s }
func modP(s *S)           { s.A[2] = 300 }

func main() {
	a := [3]int{1, 2, 3}
	b := modA(a)
	fmt.Println(a, b)
	s := S{[3]int{1, 2, 3}}
	t := modS(s)
	modP(&s)
	fmt.Println(s, t)
	f := func(x [3]int) { x[0] = -1 }
	f(a)
	fmt.Println(a)
	g := func() [3]int { return a }
	c := g()
	c[0] = 42
	fmt.Println(a, c)
}
