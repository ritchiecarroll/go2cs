package main

import "fmt"

type triple interface{ ~[3]int }

type trio [3]int

type tray[P triple] struct {
	v P
	n int
}

func id[P any](p P) P { return p }

func two[P any](a, b P) (P, P) { return a, b }

// 1: the swap through conversions.
func convSwap[P triple](q P, mk func() P) (P, P) {
	o := mk()
	o, q = P(q), P(o)
	return o, q
}

// 2: the swap through a function that returns both.
func callSwap[P triple](q P, mk func() P) (P, P) {
	o := mk()
	o, q = two(q, o)
	return o, q
}

// 3: the swap through an identity function.
func idSwap[P triple](q P, mk func() P) (P, P) {
	o := mk()
	o, q = id(q), id(o)
	return o, q
}

// 4: the swap through two temporaries.
func tempSwap[P triple](q P, mk func() P) (P, P) {
	o := mk()
	t, u := o, q
	o, q = u, t
	return o, q
}

// 5: two elements of a slice.
func sliceSwap[P triple](s []P) []P {
	s[0], s[1] = s[1], s[0]
	return s
}

// 6: two elements of an array.
func arraySwap[P triple](a, b P) [2]P {
	m := [2]P{a, b}
	m[0], m[1] = m[1], m[0]
	return m
}

// 7: two fields.
func fieldSwap[P triple](a, b P) (tray[P], tray[P]) {
	h := tray[P]{v: a}
	g := tray[P]{v: b}
	h.v, g.v = g.v, h.v
	return h, g
}

// 8: two map values.
func mapSwap[P triple](a, b P) map[string]P {
	m := map[string]P{"a": a, "b": b}
	m["a"], m["b"] = m["b"], m["a"]
	return m
}

// 9: a named result stored in a slice, then written.
func resultStored[P triple](y P) (res P, s []P) {
	res = y
	s = make([]P, 1)
	s[0] = res
	res[0] = 9
	return
}

// 10: a named result handed to an interface result.
func resultIface[P triple](y P) (res P, i any) {
	res = y
	i = res
	res[1] = 10
	return
}

// 11: a named result of a method of a generic type.
func (t tray[P]) take() (res P) {
	res = t.v
	v := res
	v[2] = 11
	return
}

// 12: a local swapped with an element of itself in a holder.
func holderSwap[P triple](y P, mk func() P) (tray[P], P) {
	h := tray[P]{v: y, n: 1}
	o := mk()
	h.v, o = o, h.v
	return h, o
}

// 13: the swap in a function literal, its own variables.
func litSwap[P triple](q P, mk func() P) (P, P) {
	f := func(a P) (P, P) {
		b := mk()
		b, a = a, b
		return b, a
	}
	return f(q)
}

// 14: a swap and then a second swap back.
func swapTwice[P triple](q P, mk func() P) (P, P) {
	o := mk()
	o, q = q, o
	o, q = q, o
	return o, q
}

// 15: a named result declared with the swap.
func resultDecl[P triple](q P, mk func() P) (res P) {
	o := mk()
	b, res := res, o
	_ = b
	res[0] = 15
	res, o = o, res
	_ = q
	return
}

func main() {
	mk := func() trio { return trio{7, 8, 9} }
	a := trio{1, 2, 3}
	b := trio{4, 5, 6}

	x, y := convSwap(a, mk)
	fmt.Println(1, x, y, a)
	x, y = callSwap(a, mk)
	fmt.Println(2, x, y, a)
	x, y = idSwap(a, mk)
	fmt.Println(3, x, y, a)
	x, y = tempSwap(a, mk)
	fmt.Println(4, x, y, a)
	fmt.Println(5, sliceSwap([]trio{a, b}), a, b)
	fmt.Println(6, arraySwap(a, b), a, b)
	h, g := fieldSwap(a, b)
	fmt.Println(7, h, g, a, b)
	m := mapSwap(a, b)
	fmt.Println(8, m["a"], m["b"], a, b)
	r, s := resultStored(a)
	fmt.Println(9, r, s, a)
	r, i := resultIface(a)
	fmt.Println(10, r, i, a)
	fmt.Println(11, tray[trio]{v: a}.take(), a)
	h, x = holderSwap(a, mk)
	fmt.Println(12, h, x, a)
	x, y = litSwap(a, mk)
	fmt.Println(13, x, y, a)
	x, y = swapTwice(a, mk)
	fmt.Println(14, x, y, a)
	fmt.Println(15, resultDecl(a, mk), a)
}
