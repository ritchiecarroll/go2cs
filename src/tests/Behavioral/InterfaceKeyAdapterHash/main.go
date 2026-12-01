package main

import (
	"fmt"
	"time"
)

// A map key's interface part hashes and compares by its DYNAMIC type and value, however the value reached the
// interface. The converted program holds some interface values behind an adapter: a foreign value converted to a
// local interface (time.Duration as a local stringer), and a pointer whose method set satisfies a local interface.
// Each key below is stored through one form and read through the other, as an array element, a struct field and the
// key itself; Go finds every one and keeps one entry per key.

type stringer interface{ String() string }

type area interface{ Area() int }

type sq struct{ s int }

func (q *sq) Area() int { return q.s * q.s }

type holder struct{ E any }

// Nine compared fields: a struct key past the eight a typed hash call takes.
type wide struct {
	A, B, C, D, E, F, G, H int
	X                      any
}

func main() {
	var s stringer = time.Duration(5)
	p := &sq{2}
	var a area = p

	ma := map[[1]any]int{}
	ma[[1]any{s}] = 1
	ma[[1]any{a}] = 2
	fmt.Println("array element:", ma[[1]any{time.Duration(5)}], ma[[1]any{p}], len(ma))
	ma[[1]any{time.Duration(5)}] = 3
	ma[[1]any{p}] = 4
	fmt.Println("array element, stored bare:", ma[[1]any{s}], ma[[1]any{a}], len(ma))

	mh := map[holder]int{}
	mh[holder{s}] = 1
	mh[holder{a}] = 2
	fmt.Println("struct field:", mh[holder{time.Duration(5)}], mh[holder{p}], len(mh))

	mw := map[wide]int{}
	mw[wide{X: s}] = 1
	mw[wide{A: 1, X: a}] = 2
	fmt.Println("wide struct field:", mw[wide{X: time.Duration(5)}], mw[wide{A: 1, X: p}], len(mw))

	mi := map[any]int{}
	mi[s] = 1
	mi[a] = 2
	mi[[1]any{s}] = 3
	fmt.Println("interface key:", mi[time.Duration(5)], mi[p], mi[[1]any{time.Duration(5)}], len(mi))

	fmt.Println("equal:", [1]any{s} == [1]any{time.Duration(5)}, holder{a} == holder{p}, any(s) == any(time.Duration(5)))
}
