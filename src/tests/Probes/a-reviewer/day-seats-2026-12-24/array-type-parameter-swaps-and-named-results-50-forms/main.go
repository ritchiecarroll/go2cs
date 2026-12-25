// Swaps, rotations and named results in generic code whose type parameter is an array (P ~[3]int): the variable that
// the same assignment writes, a call or a receive or a map read as one side, a pointer, a slice slot, a struct that
// holds P, and results that a defer or a recovered panic reads.
package main

import "fmt"

type tri [3]int
type arr3 interface{ ~[3]int }
type box[P arr3] struct {
	v P
	n int
}

func two[P arr3](a, b P) (P, P) { return a, b }
func add[P arr3](a, b P) (r P) {
	for i := range r {
		r[i] = a[i] + b[i]
	}
	return
}

func s01[P arr3](o, q P) P              { o, q = q, o; return q }
func s02[P arr3](o, q P) P              { o, q = q, o; return o }
func s03[P arr3](o, q P) (P, P)         { o, q = q, o; return o, q }
func s04[P arr3](o, q P) P              { o, q = two(q, o); return q }
func s05[P arr3](o, q P) P              { q, o = two(o, q); return q }
func s06[P arr3](a, b, c P) P           { a, b, c = b, c, a; return c }
func s07[P arr3](a, b, c P) P           { a, b, c = b, c, a; return a }
func s08[P arr3](a, b, c P) (P, P, P)   { a, b, c = c, a, b; return a, b, c }
func s09[P arr3](a, b, c P) P           { t := a; a = b; b = c; c = t; return c }
func s10[P arr3](p *P, x P) P           { *p, x = x, *p; return x }
func s11[P arr3](p *P, x P) P           { x, *p = *p, x; return x }
func s12[P arr3](ch chan P, o P) P      { var q P; o, q = <-ch, o; return q }
func s13[P arr3](m map[string]P, o P) P { var q P; o, q = m["k"], o; return q }
func s14[P arr3](m map[string]P, o P) (P, P) {
	v, ok := m["k"]
	if ok {
		o, v = v, o
	}
	return o, v
}
func s15[P arr3](o, q P) P      { o[0], q = 9, o; return q }
func s16[P arr3](o, q P) (P, P) { q, o[0] = o, 9; return q, o }
func s17[P arr3](o, q P) (P, P) { o[1], q = q[2], o; return o, q }
func s18[P arr3](w, a P) (P, P) { b, w := w, a; return b, w }
func s19[P arr3](w, a P) P      { b, w := w, a; _ = w; return b }
func s20[P arr3](o, q P) (P, P) {
	for i := 0; i < 3; i++ {
		o, q = q, o
	}
	return o, q
}
func s21[P arr3](a, b P) P {
	for i := 0; i < 4; i++ {
		a, b = b, add(a, b)
	}
	return a
}
func s22[P arr3](s []P) (prev, cur P) {
	for _, v := range s {
		prev, cur = cur, v
	}
	return
}
func s23[P arr3](s []P, x P) ([]P, P) {
	s[0], s[1] = s[1], s[0]
	s[2], x = x, s[2]
	return s, x
}
func s24[P arr3](arr [2]P, x P) ([2]P, P) {
	arr[0], arr[1] = arr[1], arr[0]
	x, arr[1] = arr[1], x
	return arr, x
}
func s25[P arr3](a, b box[P]) box[P]           { a, b = b, a; return b }
func s26[P arr3](a, b box[P]) (box[P], box[P]) { a.v, b.v = b.v, a.v; return a, b }
func (b box[P]) With(v P) (box[P], P)          { b.v, v = v, b.v; return b, v }
func (b *box[P]) Swap(v P) P                   { b.v, v = v, b.v; return v }
func s27[P arr3](a, b P, swap bool) P {
	if swap {
		a, b = b, a
	}
	return b
}
func s28[P arr3](a, b P) (P, P) {
	if a[0] > b[0] {
		a, b = b, a
	}
	return a, b
}
func s29[P arr3](o, q P) P      { f := func() { o, q = q, o }; f(); return q }
func s30[P arr3](o, q P) P      { o, q = any(q).(P), o; return q }
func s31[P arr3](o, q P) (P, P) { o, q, o[1] = q, o, 5; return o, q }
func s32[P arr3](o, q P) P {
	t := o
	o = q
	q = t
	return q
}
func s33[P arr3](o, q P) (P, P) {
	o, q = q, o
	o[2] = -1
	return q, o
}

func n01[P arr3](a P) (res P) { res = a; v := res; v[0] = 9; return }
func n02[P arr3](a P) (res P) {
	res = a
	v := res
	defer func() { res[1] = 50 }()
	v[0] = 9
	return v
}
func n03[P arr3](a P) (res, snap P) {
	res = a
	defer func() { snap = res; snap[2] = 77 }()
	res[0] = 5
	return res, res
}
func n04[P arr3](a P) (res P) {
	defer func() {
		if recover() != nil {
			res[2] = 99
		}
	}()
	res = a
	v := res
	v[0] = 9
	panic("x")
}
func n05[P arr3](a, b P) (x, y P) { x, y = a, b; x, y = y, x; return }
func n06[P arr3](a P) (res P)     { v := a; res = v; v[0] = 9; return }
func n07[P arr3](a P) (res P) {
	res = a
	func() { v := res; v[1] = 9; res[0] = 4 }()
	return
}
func n08[P arr3](a, b P) (res P) {
	res = a
	defer func() { res, b = b, res; res[0] += 1000 }()
	return b
}
func n09[P arr3](a P) (res P, err error) {
	defer func() {
		if err != nil {
			var zero P
			res = zero
		}
	}()
	res = a
	res[0] = 1
	return res, fmt.Errorf("e")
}
func n10[P arr3](a, b P) (lo, hi P) {
	lo, hi = a, b
	if lo[0] > hi[0] {
		lo, hi = hi, lo
	}
	old := lo
	lo[1] = -1
	hi = old
	return
}
func n11[P arr3](a P) (res P) {
	for i := 0; i < 2; i++ {
		v := res
		res = a
		res[i] = v[i] + 7
		a = res
	}
	return
}
func n12[P arr3](a P) (res P)      { res = a; v := res; res[2] = 30; return v }
func n13[P arr3](a P) (res box[P]) { res.v = a; v := res; v.v[0] = 9; v.n = 1; return }
func n14[P arr3](a P) (res P) {
	v := &res
	*v = a
	w := res
	(*v)[0] = 9
	return w
}
func n15[P arr3](a P) (res P, n int) {
	res = a
	v := res
	for i := range v {
		v[i]++
		n += res[i]
	}
	return
}

func run(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	f()
}

func all[P arr3](t string, fresh func() (P, P, P)) {
	a, b, c := fresh()
	u := func(name string, f func() []any) {
		a, b, c = fresh()
		run(t+" "+name, func() { fmt.Println(append(append([]any{t + " " + name, "|"}, f()...), "| still", a, b, c)...) })
	}
	u("s01 o, q = q, o; return q", func() []any { return []any{s01(a, b)} })
	u("s02 the same; return o", func() []any { return []any{s02(a, b)} })
	u("s03 the same; return both", func() []any { x, y := s03(a, b); return []any{x, y} })
	u("s04 o, q = two(q, o); return q", func() []any { return []any{s04(a, b)} })
	u("s05 q, o = two(o, q); return q", func() []any { return []any{s05(a, b)} })
	u("s06 a, b, c = b, c, a; return c", func() []any { return []any{s06(a, b, c)} })
	u("s07 the same; return a", func() []any { return []any{s07(a, b, c)} })
	u("s08 a, b, c = c, a, b; return all", func() []any { x, y, z := s08(a, b, c); return []any{x, y, z} })
	u("s09 a rotation with a temporary", func() []any { return []any{s09(a, b, c)} })
	u("s10 *p, x = x, *p; return x", func() []any { p := a; x := s10(&p, b); return []any{x, p} })
	u("s11 x, *p = *p, x; return x", func() []any { p := a; x := s11(&p, b); return []any{x, p} })
	u("s12 o, q = <-ch, o; return q", func() []any { ch := make(chan P, 1); ch <- c; return []any{s12(ch, a)} })
	u("s13 o, q = m[k], o; return q", func() []any { return []any{s13(map[string]P{"k": c}, a)} })
	u("s14 v, ok := m[k]; o, v = v, o", func() []any { m := map[string]P{"k": c}; x, y := s14(m, a); return []any{x, y, m["k"]} })
	u("s15 o[0], q = 9, o; return q", func() []any { return []any{s15(a, b)} })
	u("s16 q, o[0] = o, 9; return both", func() []any { x, y := s16(a, b); return []any{x, y} })
	u("s17 o[1], q = q[2], o", func() []any { x, y := s17(a, b); return []any{x, y} })
	u("s18 b, w := w, a; return both", func() []any { x, y := s18(a, b); return []any{x, y} })
	u("s19 the same; return b", func() []any { return []any{s19(a, b)} })
	u("s20 three swaps in a loop", func() []any { x, y := s20(a, b); return []any{x, y} })
	u("s21 a, b = b, add(a, b) four times", func() []any { return []any{s21(a, b)} })
	u("s22 prev, cur = cur, v over a range", func() []any { s := []P{a, b, c}; x, y := s22(s); return []any{x, y, s} })
	u("s23 slots of a slice", func() []any { s := []P{a, b, c}; r, x := s23(s, a); return []any{r, x} })
	u("s24 slots of an array", func() []any { arr := [2]P{a, b}; r, x := s24(arr, c); return []any{r, x, arr} })
	u("s25 a, b = b, a over a struct; return b", func() []any { x, y := box[P]{a, 1}, box[P]{b, 2}; return []any{s25(x, y), x, y} })
	u("s26 a.v, b.v = b.v, a.v", func() []any { x, y := box[P]{a, 1}, box[P]{b, 2}; r1, r2 := s26(x, y); return []any{r1, r2, x, y} })
	u("s27 a value receiver's field and a parameter", func() []any { x := box[P]{a, 1}; r, v := x.With(b); return []any{r, v, x} })
	u("s28 a pointer receiver's field and a parameter", func() []any { x := box[P]{a, 1}; v := x.Swap(b); return []any{v, x} })
	u("s29 a swap under an if; return b", func() []any { return []any{s27(a, b, true), s27(a, b, false)} })
	u("s30 the smaller first", func() []any { x, y := s28(b, a); z, w := s28(a, b); return []any{x, y, z, w} })
	u("s31 a swap inside a function literal", func() []any { return []any{s29(a, b)} })
	u("s32 a type assertion as one side", func() []any { return []any{s30(a, b)} })
	u("s33 o, q, o[1] = q, o, 5", func() []any { x, y := s31(a, b); return []any{x, y} })
	u("s34 a swap with a temporary; return q", func() []any { return []any{s32(a, b)} })
	u("s35 a swap, then a write to one side", func() []any { x, y := s33(a, b); return []any{x, y} })
	u("n01 v := res; v[0] = 9; return", func() []any { return []any{n01(a)} })
	u("n02 return v under a defer that writes res", func() []any { return []any{n02(a)} })
	u("n03 a defer copies res into a second result", func() []any { x, y := n03(a); return []any{x, y} })
	u("n04 a recovered panic reads res", func() []any { return []any{n04(a)} })
	u("n05 two named results swapped", func() []any { x, y := n05(a, b); return []any{x, y} })
	u("n06 v := a; res = v; v[0] = 9", func() []any { return []any{n06(a)} })
	u("n07 a function literal copies res and writes it", func() []any { return []any{n07(a)} })
	u("n08 a defer swaps res and a parameter", func() []any { return []any{n08(a, b)} })
	u("n09 a defer zeroes res on an error", func() []any { x, err := n09(a); return []any{x, err} })
	u("n10 lo, hi, and a copy of lo", func() []any { x, y := n10(b, a); return []any{x, y} })
	u("n11 a copy of res each turn of a loop", func() []any { return []any{n11(a)} })
	u("n12 return v after res is written", func() []any { return []any{n12(a)} })
	u("n13 a struct result copied and written", func() []any { return []any{n13(a)} })
	u("n14 res written through its pointer", func() []any { return []any{n14(a)} })
	u("n15 a copy counted against res", func() []any { x, n := n15(a); return []any{x, n} })
}

func main() {
	all("A [3]int", func() ([3]int, [3]int, [3]int) { return [3]int{1, 2, 3}, [3]int{4, 5, 6}, [3]int{7, 8, 9} })
	all("B tri", func() (tri, tri, tri) { return tri{1, 2, 3}, tri{4, 5, 6}, tri{7, 8, 9} })
}
