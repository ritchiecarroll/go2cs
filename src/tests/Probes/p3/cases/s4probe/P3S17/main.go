package main

import "fmt"

func viaTaken[P *[3]int](p P, o P) int {
	pp := &p
	p[1] = 190
	p[1] += 2
	(*pp)[2]--
	*pp = o
	p[0] = 33
	return p[0] + (*pp)[0]
}

func takenPlain(p *[3]int, o *[3]int) int {
	pp := &p
	p[1] = 190
	p[1] += 2
	(*pp)[2]--
	*pp = o
	p[0] = 33
	return p[0] + (*pp)[0]
}

func takenNested[P *[2][3]int](p P, o P) int {
	pp := &p
	q := &p[1][2]
	*q = 5
	p[0][1] += 2
	(*pp)[0][0]--
	*pp = o
	r := &p[1][2]
	*r = 6
	return p[1][2] + *q
}

func main() {
	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	fmt.Println("taken", viaTaken(&x, &y), x, y)
	fmt.Println("takenPlain", takenPlain(&x, &y), x, y)
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	h := [2][3]int{{10, 20, 30}, {40, 50, 60}}
	fmt.Println("takenNested", takenNested(&g, &h), g, h)
}
