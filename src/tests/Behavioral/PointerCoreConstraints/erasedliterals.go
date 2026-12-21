package main

import "fmt"

// An erased P goes into a composite literal as the pointer itself on every path a literal has: a keyed array or slice
// element, the inner literal of a nested elided one, and an anonymous struct or local type over P. A keyed element of
// a plain *T slice or array takes the same box.

func keyedElems[P *cell](p P) (int, int, bool, int) {
	a := [...]P{1: p}
	s := []P{2: p}
	(*a[1]).v++
	(*s[2]).v++
	return len(a), len(s), a[0] == nil && a[1] == p && s[2] == p, (*p).v
}

func keyedPlainElems(p *cell) (int, int, bool, int) {
	a := [...]*cell{1: p}
	s := []*cell{2: p}
	a[1].v++
	s[2].v++
	return len(a), len(s), a[0] == nil && a[1] == p && s[2] == p, p.v
}

func nestedElided[P *cell](p P) (bool, int) {
	ss := [][]P{{p}}
	m := map[P][]P{p: {p}}
	aa := [2][1]P{{p}}
	(*ss[0][0]).v++
	(*m[p][0]).v++
	(*aa[0][0]).v++
	return ss[0][0] == p && m[p][0] == p && aa[0][0] == p && aa[1][0] == nil, (*p).v
}

func anonStruct[P *cell](p P) (bool, int) {
	st := struct{ p P }{p}
	kt := struct{ p P }{p: p}
	(*st.p).v++
	(*kt.p).v++
	return st.p == p && kt.p == p, (*p).v
}

func localPair[P *T, T any](p P) T {
	st := struct{ p P }{p}
	type pair struct {
		a, b P
	}
	pr := pair{p, st.p}
	if pr.a != pr.b {
		var zero T
		return zero
	}
	return *pr.a
}

func erasedLiterals() {
	c1, c2, c3, c4, c5 := cell{1}, cell{2}, cell{3}, cell{4}, cell{5}
	a, s, ok, v := keyedElems(&c1)
	pa, ps, pok, pv := keyedPlainElems(&c2)
	nok, nv := nestedElided(&c3)
	sok, sv := anonStruct(&c4)
	fmt.Println("erased literals", a, s, ok, v, pa, ps, pok, pv, nok, nv, sok, sv, localPair(&c5).v, c1.v, c3.v, c4.v)
}
