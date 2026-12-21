package main

import "fmt"

// An element address two levels deep, and an element address under an array field of an element, through a type
// parameter that stands for a pointer to an array: with one core pointer type and erased. Each aliases the element
// through the pointer's box, as a plain pointer to an array does.
type nestCell struct{ in [2]int }

func nestAddr[P ~*[2][3]int](p P)          { q := &p[1][2]; *q = 7 }
func nestAddrExact[P *[2][3]int](p P)      { q := &p[1][2]; *q = 8; r := &p[0][1]; *r += 1 }
func nestField[P ~*[2]nestCell](p P)       { q := &p[1].in[0]; *q = 5 }
func nestFieldExact[P *[2]nestCell](p P)   { q := &p[1].in[1]; *q = 6 }
func nestThree[P *[2][2][2]int](p P)       { q := &p[1][0][1]; *q = 3 }
func nestThreeTilde[P ~*[2][2][2]int](p P) { q := &p[0][1][1]; *q = 4 }

// An erased P indexed where it is reached other than by its own name: a slice element, through a pointer to it, a
// call result, a map value, a local copy and a struct field. Each indexes the array the pointer names.
func reachIndex[P *[3]int](ps []P, pp *P) (int, int) {
	ps[0][1] = 50
	(*pp)[2] = 9
	ps[0][1] += 2
	(*pp)[0]--
	r := &ps[0][1]
	*r *= 10
	return ps[0][1] + (*pp)[1] + (*pp)[2], len(ps[0]) + len(*pp)
}

func reachSame[P *[3]int](p P) P { return p }

func reachCall[P *[3]int](p P, m map[string]P) int {
	m["a"][0] = 3
	return reachSame(p)[1] + m["a"][2] + m["a"][0]
}

func reachLocal[P *[3]int](p P) int {
	q := p
	q[0] = 4
	return q[0] + p[0]
}

type reachHolder[P *[3]int] struct{ p P }

func reachField[P *[3]int](h reachHolder[P]) int {
	h.p[1] = 77
	return h.p[1]
}

func reachFieldElem[P *[2]nestCell](ps []P) int {
	ps[0][1].in[0] = 9
	q := &ps[0][1].in[1]
	*q = 10
	return ps[0][1].in[0] + ps[0][1].in[1]
}

func reachTilde[P ~*[3]int](ps []P, pp *P) int {
	q := ps[0]
	q[0] = 70
	(*pp)[2] = 11
	return q[0] + ps[0][0] + (*pp)[2]
}

func nestedIndex() {
	var a [2][3]int
	nestAddr(&a)
	nestAddrExact(&a)
	var c [2]nestCell
	nestField(&c)
	nestFieldExact(&c)
	var t [2][2][2]int
	nestThree(&t)
	nestThreeTilde(&t)
	fmt.Println(a, c, t)

	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	py := &y
	s, n := reachIndex([]*[3]int{&x}, &py)
	fmt.Println(s, n, x, y)
	fmt.Println(reachCall(&x, map[string]*[3]int{"a": &y}), y)
	fmt.Println(reachLocal(&x), x)
	fmt.Println(reachField(reachHolder[*[3]int]{&x}), x)
	var d [2]nestCell
	fmt.Println(reachFieldElem([]*[2]nestCell{&d}), d)
	fmt.Println(reachTilde([]*[3]int{&x}, &py), x, y)
}
