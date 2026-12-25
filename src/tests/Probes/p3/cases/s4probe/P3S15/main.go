package main

import (
	"fmt"
	"sync"
)

// the parameter's own name used outside and inside a func literal
func mixLit[P *[3]int](p P) int {
	p[0] = 1
	g := func() { p[1] = 2; p[1] += 3; p[2]-- }
	g()
	return p[0] + p[1]
}

func mixDefer[P *[3]int](p P) {
	p[0]++
	defer func() { p[2] = 9; p[1]-- }()
	p[0] += 10
}

func mixGo[P *[3]int](p P) {
	var wg sync.WaitGroup
	wg.Add(1)
	p[0]++
	go func() { p[1] = 30; wg.Done() }()
	wg.Wait()
}

func litAssign[P *[3]int](p, o P) int {
	f := func() { p = o; p[1] = 77 }
	f()
	p[2] = 78
	return p[1]
}

func ownRange[P *[3]int](p P) int {
	n := 0
	for i := range p {
		p[i] += i
		n += p[i]
	}
	for i, v := range p {
		n += i * v
	}
	return n
}

func reassign2T[P ~*[2][3]int](p, o P) int {
	q := &p[1][2]
	p = o
	r := &p[1][2]
	*q = 55
	*r = 66
	p[0][0]++
	return *q + *r
}

func reassign2E[P *[2][3]int](p, o P) int {
	q := &p[1][2]
	p = o
	r := &p[1][2]
	*q = 55
	*r = 66
	p[0][0]++
	return *q + *r
}

// two type parameters: Q points at an array of P
func two[P *[3]int, Q *[2]P](q Q) int {
	q[0][1] = 5
	q[1][2] += 2
	q[0][0]--
	a := &q[0][1]
	*a += 100
	return q[0][1] + q[1][2]
}

func twoT[P ~*[3]int, Q ~*[2]P](q Q) int {
	q[0][1] = 6
	q[1][2] += 2
	q[0][0]--
	a := &q[0][1]
	*a += 100
	return q[0][1] + q[1][2]
}

// a result of a generic call with an explicit instantiation, and a conversion
func conv[P *[3]int](p P) int {
	P(p)[1] = 41
	P(p)[2] = 42
	return P(p)[1] + P(p)[2]
}

func main() {
	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	fmt.Println("mixLit", mixLit(&x), x)
	mixDefer(&x)
	fmt.Println("mixDefer", x)
	mixGo(&x)
	fmt.Println("mixGo", x)
	fmt.Println("litAssign", litAssign(&x, &y), x, y)
	fmt.Println("ownRange", ownRange(&x), x)
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	h := [2][3]int{{10, 20, 30}, {40, 50, 60}}
	fmt.Println("reassign2T", reassign2T(&g, &h), g, h)
	fmt.Println("reassign2E", reassign2E(&g, &h), g, h)
	qa := [2]*[3]int{&x, &y}
	fmt.Println("two", two(&qa), x, y)
	fmt.Println("twoT", twoT(&qa), x, y)
	fmt.Println("conv", conv(&x), x)
}
