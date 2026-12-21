package main

import "fmt"

// A defined pointer type as the argument of a pointer-core type parameter (`P ~*E`): nil, a read and a write
// through P, as P1's core-pointer route renders them for whatever type P is.
func derefOr[P ~*E, E any](p P, d E) E {
	if p == nil {
		return d
	}
	return *p
}

func setThrough[P ~*E, E any](p P, v E) { *p = v }

func genericArm() {
	var none PT
	n := 5
	setThrough(PT(&n), 9)
	fmt.Println("generic", derefOr(none, -1), derefOr(PT(&n), -1), n)
}
