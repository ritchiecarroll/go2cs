package main

import (
	"fmt"
	"sync"
)

type cell struct{ x int }

func (c *cell) inc() { c.x++ }

func set(q *int, v int) { *q = v }

func directT[P ~*[2]cell](p P) int {
	p[0].inc()
	p[1].inc()
	p[1].inc()
	return p[0].x*10 + p[1].x
}

func directE[P *[2]cell](p P) int {
	p[0].inc()
	p[1].inc()
	p[1].inc()
	return p[0].x*10 + p[1].x
}

func starAddrT[P ~*[3]int](p P) int {
	*&p[1] = 3
	(*(&p[2]))++
	p[0]++
	return p[0] + p[1] + p[2]
}

func starAddrE[P *[3]int](p P) int {
	*&p[1] = 3
	(*(&p[2]))++
	p[0]++
	return p[0] + p[1] + p[2]
}

func deferT[P ~*[3]int](p, o P, i int) {
	defer set(&p[i], 70)
	p = o
	i = 0
}

func deferE[P *[3]int](p, o P, i int) {
	defer set(&p[i], 71)
	p = o
	i = 0
}

func goT[P ~*[3]int](p, o P, i int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func(q *int) { *q = 80; wg.Done() }(&p[i])
	p = o
	i = 0
	wg.Wait()
}

func goE[P *[3]int](p, o P, i int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func(q *int) { *q = 81; wg.Done() }(&p[i])
	p = o
	i = 0
	wg.Wait()
}

func argT[P ~*[3]int](p P) { set(&p[2], 90) }

func argE[P *[3]int](p P) { set(&p[2], 91) }

func reassignT[P ~*[3]int](p, o P) int {
	q := &p[1]
	p = o
	*q = 55
	r := &p[1]
	*r = 66
	return *q + *r
}

func reassignE[P *[3]int](p, o P) int {
	q := &p[1]
	p = o
	*q = 55
	r := &p[1]
	*r = 66
	return *q + *r
}

func ptrToPtrT[P ~*[3]int](pp *P) int {
	q := &(*pp)[1]
	*q = 17
	return (*pp)[1]
}

func ptrToPtrE[P *[3]int](pp *P) int {
	q := &(*pp)[1]
	*q = 17
	return *q
}

func main() {
	c := [2]cell{{1}, {2}}
	fmt.Println("directT", directT(&c), c)
	fmt.Println("directE", directE(&c), c)
	a, b := [3]int{1, 2, 3}, [3]int{4, 5, 6}
	fmt.Println("starAddrT", starAddrT(&a), a)
	fmt.Println("starAddrE", starAddrE(&a), a)
	deferT(&a, &b, 2)
	fmt.Println("deferT", a, b)
	deferE(&a, &b, 1)
	fmt.Println("deferE", a, b)
	goT(&a, &b, 2)
	fmt.Println("goT", a, b)
	goE(&a, &b, 1)
	fmt.Println("goE", a, b)
	argT(&a)
	fmt.Println("argT", a)
	argE(&a)
	fmt.Println("argE", a)
	fmt.Println("reassignT", reassignT(&a, &b), a, b)
	fmt.Println("reassignE", reassignE(&a, &b), a, b)
	pa := &a
	fmt.Println("ptrToPtrT", ptrToPtrT(&pa), a)
	a[1] = 0
	fmt.Println("ptrToPtrE", ptrToPtrE(&pa), a)
}
