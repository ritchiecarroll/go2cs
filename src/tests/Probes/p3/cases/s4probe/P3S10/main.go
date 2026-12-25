package main

import "fmt"

type cell struct {
	x  int
	in [2]int
}

func nestedPlain(p *[2][3]int) int {
	q := &p[1][2]
	*q = 9
	return p[1][2]
}

func innerPlain(p *[2]cell) int {
	q := &p[1].in[0]
	*q = 3
	return p[1].in[0]
}

func nestedW[P ~*[2][3]int](p P) int {
	var a *[2][3]int = p
	q := &a[1][2]
	*q = 8
	return p[1][2]
}

func innerW[P ~*[2]cell](p P) int {
	var a *[2]cell = p
	q := &a[1].in[0]
	*q = 4
	return p[1].in[0]
}

func nestedWE[P *[2][3]int](p P) int {
	var a *[2][3]int = p
	q := &a[1][2]
	*q = 7
	return p[1][2]
}

func readW[P *[3]int](ps []P) int {
	var a *[3]int = ps[0]
	a[1] = 50
	return a[1]
}

func main() {
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	c := [2]cell{{x: 1}, {x: 3}}
	fmt.Println(nestedPlain(&g), g, innerPlain(&c), c)
	fmt.Println(nestedW(&g), g, innerW(&c), c, nestedWE(&g), g)
	a := [3]int{1, 2, 3}
	fmt.Println(readW([]*[3]int{&a}), a)
}
