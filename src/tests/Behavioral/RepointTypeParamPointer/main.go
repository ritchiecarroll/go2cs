// A pointer parameter that a func literal assigns keeps its box and takes no entry alias, so every later read and
// write in the body goes through the new target (see PointerParamClosureRepoint). The converter found those
// parameters by their Go type being a pointer, which left out a type parameter whose core is a pointer
// (`[P *int]`). Such a parameter is erased to its box like a plain pointer and took the entry alias, so the
// literal's `p = other` was written as a store through the alias (`Ꮡp.Value = other`) instead of a repoint.
// A repoint in the body itself (`p = other` with no literal) missed the same way: the repoint test asked whether
// the right side was a pointer, and an erased type parameter's type is not, so the box was assigned into the
// parameter's value alias: a compile error, or, for `p = nil`, a silent write of the zero value into the caller's
// variable. Each function's comment gives what Go prints.
package main

import "fmt"

type pair struct{ x, y int }

type intPtr interface{ *int }

type counter struct{ n int }

func (c *counter) set(v int) { c.n = v }

type setter[T any] interface {
	*T
	set(int)
}

// plain is the control, a *int parameter: the write lands in other, 1 2.
func plain(p *int, other *int) {
	f := func() { p = other }
	f()
	*p = 2
}

// generic writes through a type parameter with a pointer core after the literal moved it: 1 2.
func generic[P *int](p P, other P) {
	f := func() { p = other }
	f()
	*p = 2
}

// named does the same under a named constraint: 1 2.
func named[P intPtr](p P, other P) {
	f := func() { p = other }
	f()
	*p = 2
}

// readAfter reads the value after the literal moved the parameter: 7.
func readAfter[P *int](p P, other P) int {
	f := func() { p = other }
	f()
	return *p
}

// field reads a struct field through the moved parameter: 30.
func field[P *pair](p P, other P) int {
	f := func() { p = other }
	f()
	return (*p).x
}

// idiom moves a pointer-method parameter (`PT setter[T]`) and calls its method through it: 1 2.
func idiom[T any, PT setter[T]](p PT, other PT) {
	f := func() { p = other }
	f()
	p.set(2)
}

// bodyMoved repoints the parameter in the body itself, with no func literal, and writes through it: 1 2.
func bodyMoved[P *int](p P, other P) {
	p = other
	*p = 2
}

// fromParam repoints a plain *int parameter from a type parameter value and writes through it: 3, then 1 3.
func fromParam[P *int](q *int, p P) int {
	q = p
	*q = 3
	return *q
}

// toNil sets the parameter to nil, which moves it and leaves the target alone: true, then 1.
func toNil[P *int](p P) bool {
	p = nil
	return p == nil
}

// swap exchanges the two parameters in one tuple assignment, which moves both, then writes through p, which now
// points at the second argument: 1 5.
func swap[P *int](p, q P) {
	p, q = q, p
	*p = 5
}

// shadowed assigns a literal's own p, which shadows the parameter, so the parameter does not move
// and the write lands in its first target: 2 1.
func shadowed[P *int](p P, other P) {
	f := func() {
		p := other
		_ = p
	}
	f()
	*p = 2
}

func main() {
	a, b := 1, 1
	plain(&a, &b)
	fmt.Println("plain:", a, b)

	a, b = 1, 1
	generic(&a, &b)
	fmt.Println("generic:", a, b)

	a, b = 1, 1
	named(&a, &b)
	fmt.Println("named:", a, b)

	c, d := 3, 7
	fmt.Println("readAfter:", readAfter(&c, &d))

	fmt.Println("field:", field(&pair{10, 20}, &pair{30, 40}))

	x, y := &counter{1}, &counter{1}
	idiom(x, y)
	fmt.Println("idiom:", x.n, y.n)

	a, b = 1, 1
	bodyMoved(&a, &b)
	fmt.Println("bodyMoved:", a, b)

	a, b = 1, 1
	fmt.Println("fromParam:", fromParam(&a, &b), a, b)

	a = 1
	fmt.Println("toNil:", toNil(&a), a)

	a, b = 1, 1
	swap(&a, &b)
	fmt.Println("swap:", a, b)

	a, b = 1, 1
	shadowed(&a, &b)
	fmt.Println("shadowed:", a, b)
}
