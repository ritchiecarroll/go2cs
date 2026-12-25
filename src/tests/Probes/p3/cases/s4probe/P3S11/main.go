package main

import (
	"fmt"
	"sync"
)

type cell struct {
	x   int
	in  [2]int
	in2 [2][2]int
	sub inner
	ptr *[2]int
}

type inner struct{ in [3]int }

func (c *cell) inc() { c.x++ }

func set(q *int, v int) { *q = v }

var calls int

func idx(i int) int { calls++; return i }

// two levels: read, write, +=, -- through the address
func n2T[P ~*[2][3]int](p P) int {
	q := &p[1][2]
	r := *q
	*q = 7
	*q += 3
	(*q)--
	*&p[0][1] = 5
	(*(&p[0][2]))++
	return r + *q + p[1][2]
}

func n2E[P *[2][3]int](p P) int {
	q := &p[1][2]
	r := *q
	*q = 7
	*q += 3
	(*q)--
	*&p[0][1] = 5
	(*(&p[0][2]))++
	return r + *q + p[1][2]
}

func n3T[P ~*[2][2][2]int](p P) int {
	q := &p[1][0][1]
	*q += 4
	(*q)--
	return *q + p[1][0][1]
}

func n3E[P *[2][2][2]int](p P) int {
	q := &p[1][0][1]
	*q += 4
	(*q)--
	return *q + p[1][0][1]
}

// through fields
func fT[P ~*[2]cell](p P) int {
	a := &p[1].in[0]
	*a = 3
	b := &p[1].in2[1][0]
	*b += 4
	c := &p[0].sub.in[2]
	(*c)--
	return *a + *b + *c
}

func fE[P *[2]cell](p P) int {
	a := &p[1].in[0]
	*a = 3
	b := &p[1].in2[1][0]
	*b += 4
	c := &p[0].sub.in[2]
	(*c)--
	return *a + *b + *c
}

func fpT[P ~*[2]cell](p P) int {
	a := &p[1].ptr[1]
	*a += 6
	return *a
}

func fpE[P *[2]cell](p P) int {
	a := &p[1].ptr[1]
	*a += 6
	return *a
}

// a field of a nested element, and a method on one
func nfT[P ~*[2][2]cell](p P) int {
	a := &p[1][0].x
	*a += 2
	p[1][0].inc()
	f := p[0][1].inc
	f()
	b := &p[1][1].in[1]
	*b = 9
	return *a + p[0][1].x + *b
}

func nfE[P *[2][2]cell](p P) int {
	a := &p[1][0].x
	*a += 2
	p[1][0].inc()
	f := p[0][1].inc
	f()
	b := &p[1][1].in[1]
	*b = 9
	return *a + p[0][1].x + *b
}

// index calls are made once each
func icT[P ~*[2][3]int](p P) int {
	q := &p[idx(1)][idx(0)]
	*q += 100
	return *q
}

func icE[P *[2][3]int](p P) int {
	q := &p[idx(1)][idx(0)]
	*q += 100
	return *q
}

func deferT[P ~*[2][3]int](p, o P, i, j int) {
	defer set(&p[i][j], 70)
	p = o
	i, j = 0, 0
}

func deferE[P *[2][3]int](p, o P, i, j int) {
	defer set(&p[i][j], 71)
	p = o
	i, j = 0, 0
}

func goT[P ~*[2][3]int](p, o P, i, j int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func(q *int) { *q = 80; wg.Done() }(&p[i][j])
	p = o
	i, j = 0, 0
	wg.Wait()
}

func goE[P *[2][3]int](p, o P, i, j int) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func(q *int) { *q = 81; wg.Done() }(&p[i][j])
	p = o
	i, j = 0, 0
	wg.Wait()
}

func eqT[P ~*[2][3]int](p P) bool { return &p[1][2] == &p[1][2] && &p[1][2] != &p[1][1] }

func eqE[P *[2][3]int](p P) bool { return &p[1][2] == &p[1][2] && &p[1][2] != &p[1][1] }

func retT[P ~*[2][3]int](p P) *int { return &p[0][0] }

func retE[P *[2][3]int](p P) *int { return &p[0][0] }

func rowT[P ~*[2][3]int](p P) *[3]int { return &p[1] }

func rowE[P *[2][3]int](p P) *[3]int { return &p[1] }

func oobT[P ~*[2][3]int](p P, i int) (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	q := &p[1][i]
	*q = 1
	return "no panic"
}

func oobE[P *[2][3]int](p P, i int) (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	q := &p[1][i]
	*q = 1
	return "no panic"
}

func nilT[P ~*[2][3]int](p P) (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	q := &p[1][2]
	*q = 1
	return "no panic"
}

func nilE[P *[2][3]int](p P) (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	q := &p[1][2]
	*q = 1
	return "no panic"
}

type grid [2][3]int
type pgrid *grid

func namedT[P ~*grid](p P) int {
	q := &p[1][1]
	*q += 40
	return *q
}

func main() {
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	h := [2][3]int{{10, 20, 30}, {40, 50, 60}}
	fmt.Println("n2T", n2T(&g), g)
	fmt.Println("n2E", n2E(&g), g)
	t := [2][2][2]int{{{1, 2}, {3, 4}}, {{5, 6}, {7, 8}}}
	fmt.Println("n3T", n3T(&t), t)
	fmt.Println("n3E", n3E(&t), t)
	side := [2]int{1, 2}
	c := [2]cell{{x: 1}, {x: 3, ptr: &side}}
	fmt.Println("fT", fT(&c), c[0].in, c[0].sub, c[1].in, c[1].in2)
	fmt.Println("fE", fE(&c), c[0].in, c[0].sub, c[1].in, c[1].in2)
	fmt.Println("fpT", fpT(&c), side)
	fmt.Println("fpE", fpE(&c), side)
	var cc [2][2]cell
	fmt.Println("nfT", nfT(&cc), cc[1][0].x, cc[0][1].x, cc[1][1].in)
	fmt.Println("nfE", nfE(&cc), cc[1][0].x, cc[0][1].x, cc[1][1].in)
	fmt.Println("icT", icT(&g), calls, g)
	fmt.Println("icE", icE(&g), calls, g)
	deferT(&g, &h, 1, 2)
	fmt.Println("deferT", g, h)
	deferE(&g, &h, 1, 1)
	fmt.Println("deferE", g, h)
	goT(&g, &h, 0, 2)
	fmt.Println("goT", g, h)
	goE(&g, &h, 0, 1)
	fmt.Println("goE", g, h)
	fmt.Println("eq", eqT(&g), eqE(&g))
	*retT(&g) = 91
	*retE(&h) = 92
	rowT(&g)[2] = 93
	rowE(&h)[2] = 94
	fmt.Println("ret", g, h)
	fmt.Println("oob", oobT(&g, 3), oobE(&g, 3), oobT(&g, 2), oobE(&g, 1), g)
	fmt.Println("nil", nilT[*[2][3]int](nil), nilE[*[2][3]int](nil))
	var gr grid
	fmt.Println("named", namedT(&gr), namedT(pgrid(&gr)), gr)
}
