package main

import "fmt"

// An erased P is the pointer type itself wherever it is written: as a type argument of a generic type, a generic
// function or a container type, and as the value in a slice, array, map or channel of P, where the pointer goes in.

type slotOf[P *T, T any] struct{ p P }

func (s slotOf[P, T]) read() T { return *s.p }

type intSlot[P ~*int] struct{ p P }

func identity[T any](t T) T { return t }

func viaSlot[P *T, T any](p P) T {
	s := slotOf[P, T]{p: p}
	u := slotOf[P, T]{p}
	if u.p != s.p {
		var zero T
		return zero
	}
	return u.read()
}

func viaIntSlot[P *int](p P) int {
	s := intSlot[P]{p: p}
	*s.p += 1
	return *s.p
}

func viaContainers[P *cell](p P) (int, int, int, int) {
	(*p).v++
	q := identity[P](p)
	s := []P{p, q}
	a := [2]P{p, q}
	plain := []*cell{p}
	keys := map[P]int{p: 1}
	vals := map[int]P{1: p}
	keys[p] += 2
	n, ok := keys[p]
	ch := make(chan P, 1)
	ch <- p
	got := <-ch
	(*got).v += 10
	if !ok || s[1] != a[0] || plain[0] != vals[1] {
		return 0, 0, 0, 0
	}
	return (*q).v, len(s) + len(a) + len(plain), n + keys[p], (*vals[1]).v
}

func erasedTypeArgs() {
	c := cell{v: 7}
	x := 4
	a, b, d, e := viaContainers(&c)
	fmt.Println("erased type arguments", viaSlot(&c).v, viaIntSlot(&x), x, a, b, d, e, c.v)
}
