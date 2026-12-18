package main

import "fmt"

// A local slice, array or map type over an erased P names P's pointer type (`type ps []P` is a slice of *cell); over
// `[P *T, T any]` it binds T. A keyed or positional interface element from a pointer parameter holds the pointer
// itself, so a write through the pointer is seen through the interface.

func localErasedTypes[P *cell](p P) (int, int) {
	type ps []P
	type mp map[P]int
	s := ps{p, p}
	m := mp{p: 3}
	(*s[1]).v++
	return len(s), m[p] + (*p).v
}

func localBoundTypes[P *T, T any](p P, t T) (int, bool) {
	type mp map[P]T
	type ps [2]P
	m := mp{p: t}
	a := ps{1: p}
	return len(m), a[1] == p && a[0] == nil
}

func pointerIfaceElems(p *ev) string {
	s := []fmt.Stringer{1: p}
	a := [...]fmt.Stringer{2: p}
	m := map[int]fmt.Stringer{1: p}
	l := []fmt.Stringer{p}
	p.n++
	return fmt.Sprint(s[1], a[2], m[1], l[0], s[0] == nil, len(a))
}

func erasedLocals() {
	c := cell{1}
	n, m := localErasedTypes(&c)
	k, ok := localBoundTypes(&c, c)
	e := ev{5}
	fmt.Println("erased locals", n, m, k, ok, pointerIfaceElems(&e))
}
