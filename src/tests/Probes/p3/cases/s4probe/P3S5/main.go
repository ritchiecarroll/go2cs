package main

import "fmt"

type cell struct{ x int }

func (c *cell) inc() { c.x++ }

func set(q *int) { *q = 41 }

// approximate core
func addrT[P ~*[3]int](p P) int {
	q := &p[1]
	*q = 41
	return p[1]
}

func addrVarT[P ~*[3]int](p P, i int) int {
	q := &p[i]
	*q = 42
	return p[i]
}

func argT[P ~*[3]int](p P) int {
	set(&p[2])
	return p[2]
}

func fieldT[P ~*[2]cell](p P) int {
	q := &p[1].x
	*q = 7
	return p[1].x
}

func methodT[P ~*[2]cell](p P) int {
	p[1].inc()
	c := &p[0]
	c.inc()
	return p[1].x*10 + p[0].x
}

// exact (erased) core
func addrE[P *[3]int](p P) int {
	q := &p[1]
	*q = 41
	return p[1]
}

func argE[P *[3]int](p P) int {
	set(&p[2])
	return p[2]
}

func methodE[P *[2]cell](p P) int {
	p[1].inc()
	c := &p[0]
	c.inc()
	return p[1].x*10 + p[0].x
}

// no type parameter
func addrPlain(p *[3]int) int {
	q := &p[1]
	*q = 41
	return p[1]
}

func main() {
	a := [3]int{1, 2, 3}
	fmt.Println("addrT", addrT(&a), a)
	fmt.Println("addrVarT", addrVarT(&a, 0), a)
	fmt.Println("argT", argT(&a), a)
	c := [2]cell{{1}, {3}}
	fmt.Println("fieldT", fieldT(&c), c)
	fmt.Println("methodT", methodT(&c), c)
	b := [3]int{1, 2, 3}
	fmt.Println("addrE", addrE(&b), b)
	fmt.Println("argE", argE(&b), b)
	d := [2]cell{{1}, {3}}
	fmt.Println("methodE", methodE(&d), d)
	e := [3]int{1, 2, 3}
	fmt.Println("addrPlain", addrPlain(&e), e)
}
