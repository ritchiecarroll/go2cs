package main

import "fmt"

type triple interface{ ~[3]int }

type trio [3]int

type tray[P triple] struct {
	v P
	n int
}

func at[P any](s []P, i int) P { return s[i] }

// 1: parenthesised swap.
func parenSwap[P triple](q P, mk func() P) P {
	o := mk()
	(o), q = q, (o)
	return q
}

// 2: three-way rotation, every one returned.
func rotate3[P triple](q P, mk func() P) (P, P, P) {
	o := mk()
	t := mk()
	t[0] = 50
	o, q, t = q, t, o
	return o, q, t
}

// 3: a field's element written beside the read of the holder.
func holderElem[P triple](y P) (tray[P], tray[P]) {
	h := tray[P]{v: y, n: 1}
	var g tray[P]
	h.v[0], g = 9, h
	return h, g
}

// 4: the holder's field written beside the read.
func holderField[P triple](y P) (tray[P], tray[P]) {
	h := tray[P]{v: y, n: 1}
	var g tray[P]
	h.n, g = 7, h
	g.v[1] = 77
	return h, g
}

// 5: the read inside a composite literal, an element written beside it.
func intoLiteral[P triple](mk func() P) (P, tray[P]) {
	o := mk()
	var w tray[P]
	o[0], w = 9, tray[P]{v: o, n: 2}
	return o, w
}

// 6: the same value read twice in one assignment.
func twice[P triple](mk func() P) (P, P) {
	o := mk()
	var q, r P
	q, r = o, o
	q[0] = 61
	r[1] = 62
	return q, r
}

// 7: declares b, assigns w from itself and b from a.
func declSelf[P triple](a P, mk func() P) (P, P, P) {
	w := mk()
	b, w := a, w
	b[0] = 71
	w[1] = 72
	return a, b, w
}

// 8: the declaring assignment in an if's init.
func declInIf[P triple](a P, mk func() P) (r P, s P) {
	w := mk()
	if b, w := w, a; b[0] > 0 {
		w[2] = 83
		r, s = b, w
	}
	w[0] = 80
	return
}

// 9: the declaring assignment in a for's init.
func declInFor[P triple](a P, mk func() P) (r P, s P) {
	w := mk()
	for b, w := w, a; b[0] < 100; b[0] += 60 {
		w[2]++
		r, s = b, w
	}
	return
}

// 10: a named result of a function literal.
func litResult[P triple](y P) (P, P) {
	f := func() (res P) {
		res = y
		v := res
		v[0] = 9
		return
	}
	return f(), y
}

// 11: a named result read into a local, the local returned, the result written after.
func resultAfter[P triple](y P) (res P, other P) {
	res = y
	v := res
	res[1] = 111
	other = v
	return
}

// 12: a named result behind a recovered panic.
func recovered[P triple](y P) (res P) {
	defer func() { recover() }()
	res = y
	v := res
	v[0] = 9
	var s []int
	_ = s[v[0]]
	return v
}

// 13: an element written beside the read, the write on the left of it.
func elemLeft[P triple](mk func() P) (P, P) {
	o := mk()
	var q P
	q, o[2] = o, 99
	return o, q
}

// 14: swap of two locals, both returned and the caller writes one.
func swapBoth[P triple](mk func() P) (P, P) {
	o := mk()
	q := mk()
	q[0] = 140
	o, q = q, o
	return o, q
}

// 15: swap inside a loop, values kept in a slice.
func swapLoop[P triple](s []P, y P) []P {
	out := make([]P, 0, len(s))
	o := y
	for _, q := range s {
		o, q = q, o
		out = append(out, q)
	}
	out = append(out, o)
	return out
}

// 16: a type parameter with no array core, the type argument an array.
func swapAny[E any](q E, mk func() E) (E, E) {
	o := mk()
	o, q = q, o
	return o, q
}

// 17: the swap through a temporary.
func swapTemp[P triple](q P, mk func() P) (P, P) {
	o := mk()
	t := o
	o = q
	q = t
	return o, q
}

// 18: an element swap inside one value.
func elemSwap[P triple](mk func() P) (P, P) {
	o := mk()
	q := o
	o[0], o[2] = o[2], o[0]
	return o, q
}

// 19: one value into two holders.
func twoHolders[P triple](mk func() P) (tray[P], tray[P]) {
	o := mk()
	var a, b tray[P]
	a.v, b.v = o, o
	a.v[0] = 191
	b.v[1] = 192
	return a, b
}

// 20: a swap of holders.
func swapHolders[P triple](q tray[P], mk func() P) (tray[P], tray[P]) {
	o := tray[P]{v: mk(), n: 20}
	o, q = q, o
	o.v[2] = 203
	return o, q
}

// 21: a named result swapped with a local.
func swapResult[P triple](y P, mk func() P) (res P, o P) {
	res = y
	o = mk()
	o, res = res, o
	return
}

// 22: a variable assigned from itself beside another.
func selfAssign[P triple](mk func() P) (P, P) {
	o := mk()
	var q P
	o, q = o, o
	q[0] = 221
	return o, q
}

func main() {
	mk := func() trio { return trio{7, 8, 9} }
	a := trio{1, 2, 3}

	fmt.Println(1, parenSwap(a, mk), a)
	x, y, z := rotate3(a, mk)
	x[1] = 21
	fmt.Println(2, x, y, z, a)
	h, g := holderElem(a)
	fmt.Println(3, h, g, a)
	h, g = holderField(a)
	fmt.Println(4, h, g, a)
	o, w := intoLiteral(mk)
	fmt.Println(5, o, w)
	q, r := twice(mk)
	fmt.Println(6, q, r)
	x, y, z = declSelf(a, mk)
	fmt.Println(7, x, y, z, a)
	x, y = declInIf(a, mk)
	fmt.Println(8, x, y, a)
	x, y = declInFor(a, mk)
	fmt.Println(9, x, y, a)
	x, y = litResult(a)
	fmt.Println(10, x, y, a)
	x, y = resultAfter(a)
	fmt.Println(11, x, y, a)
	fmt.Println(12, recovered(a), a)
	x, y = elemLeft(mk)
	fmt.Println(13, x, y)
	x, y = swapBoth(mk)
	x[1] = 141
	fmt.Println(14, x, y)
	s := []trio{{1, 1, 1}, {2, 2, 2}, {3, 3, 3}}
	out := swapLoop(s, a)
	out[0][0] = 150
	fmt.Println(15, out, s, a)
	x, y = swapAny(a, mk)
	x[0] = 160
	fmt.Println(16, x, y, a)
	x, y = swapTemp(a, mk)
	x[0] = 170
	fmt.Println(17, x, y, a)
	x, y = elemSwap(mk)
	fmt.Println(18, x, y)
	h, g = twoHolders(mk)
	fmt.Println(19, h, g)
	h, g = swapHolders(tray[trio]{v: a, n: 1}, mk)
	fmt.Println(20, h, g, a)
	x, y = swapResult(a, mk)
	x[0] = 210
	fmt.Println(21, x, y, a)
	x, y = selfAssign(mk)
	fmt.Println(22, x, y)
}
