package main

import "fmt"

// A variable declared with its type and a value, whose address is taken or which a function literal writes: it takes the
// value at once, and no zero value of the type parameter is asked for, which an unnamed array has none of here.

type kept2[E any] struct {
	V E
	n int
}

func declaredBoxed[E any](a E) E {
	var v E = a
	p := &v
	return *p
}

func declaredBoxedStruct[E any](a E) kept2[E] {
	var v kept2[E] = kept2[E]{V: a, n: 1}
	p := &v
	p.n++
	return *p
}

func declaredCaptured[E any](a, b E) (out []E) {
	var v E = a
	func() { v = b }()
	return append(out, v)
}

func declaredInferred[E any](a E) E {
	var v = a
	p := &v
	return *p
}

func declaredTwo[E any](a, b E) []E {
	var v, w E = a, b
	p, q := &v, &w
	*p, *q = *q, *p
	return []E{v, w}
}

func declaredCore[E ~[2]int](a E) (E, E) {
	var v E = a
	p := &v[1]
	*p = 9
	return v, a
}

type cellBox[E any] struct{ v E }

func (b cellBox[E]) copied() E {
	var v E = b.v
	p := &v
	return *p
}

func declaredValues() {
	a, b := [2]int{1, 2}, [2]int{8, 9}
	boxed, boxedStruct, captured, inferred, two := declaredBoxed[[2]int], declaredBoxedStruct[[2]int], declaredCaptured[[2]int], declaredInferred[[2]int], declaredTwo[[2]int]
	fmt.Println("declared with a value, func values:", boxed(a), boxedStruct(a), captured(a, b), inferred(a), two(a, b))
	fmt.Println("declared with a value, calls:", declaredBoxed(a), declaredBoxedStruct(a), declaredCaptured(a, b), declaredInferred(a), declaredTwo(a, b))
	fmt.Println(declaredCore(a))
	fmt.Println("in a method:", cellBox[[2]int]{a}.copied(), declaredBoxed("s"), declaredBoxedStruct(7), declaredTwo(1, 2))
}
