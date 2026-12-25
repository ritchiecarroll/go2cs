package main

import "fmt"

type A = [3]int

type S struct {
	a [2]int
	n int
}

type H struct {
	arr A
	s   S
	m   map[string]A
	xs  []A
	p   *A
}

func fromParam(t A) (r A)           { r = t; return }
func fromPtr(p *A) (r A)            { r = *p; return }
func fromField(h *H) (r A)          { r = h.arr; return }
func fromFieldS(h *H) (r S)         { r = h.s; return }
func fromInner(h *H) (r [2]int)     { r = h.s.a; return }
func fromSlice(xs []A, i int) (r A) { r = xs[i]; return }
func fromMap(m map[string]A) (r A)  { r = m["k"]; return }
func fromMapOk(m map[string]A) (r A, ok bool) {
	r, ok = m["k"]
	return
}
func fromChan(ch chan A) (r A) { r = <-ch; return }
func fromChanOk(ch chan A) (r A, ok bool) {
	r, ok = <-ch
	return
}
func fromAny(x any) (r A) { r = x.(A); return }
func fromAnyOk(x any) (r A, ok bool) {
	r, ok = x.(A)
	return
}
func fromSwitch(x any) (r A) {
	switch v := x.(type) {
	case A:
		r = v
	case *A:
		r = *v
	}
	return
}
func fromRange(xs []A) (r A) {
	for _, r = range xs {
	}
	return
}
func fromRangeArr(xs [2]A) (i int, r A) {
	for i, r = range xs {
	}
	return
}
func fromRangeMap(m map[string]A) (k string, r A) {
	for k, r = range m {
	}
	return
}
func fromSelect(ch chan A) (r A, ok bool) {
	select {
	case r, ok = <-ch:
	default:
	}
	return
}
func fromTuple(h *H) (r A, q S) { r, q = h.arr, h.s; return }
func swapped(a, b A) (x, y A) {
	x, y = a, b
	x, y = y, x
	return
}
func fromCall(h *H) (r A) { r = fromField(h); return }
func fromClosure(h *H) (r A) {
	get := func() A { return h.arr }
	r = get()
	return
}
func fromRecv(h H) (r A)       { r = h.arr; return }
func (h H) val() (r A)         { r = h.arr; return }
func (h *H) ptr() (r A)        { r = h.arr; return }
func (h H) valS() (r S, n int) { r, n = h.s, h.s.n; return }
func fromCond(h *H, c bool) (r A) {
	if c {
		r = h.arr
		return
	}
	r = *h.p
	return
}
func fromElem2(g *[2]A, i int) (r A) { r = g[i]; return }
func fromConv(t [3]int) (r A)        { r = A(t); return }
func param(r A) A                    { return r }
func paramNamed(t A) (r A, u A)      { r, u = t, t; return }
func fromVar() (r A) {
	var v A
	v[0] = 1
	r = v
	v[1] = 2
	return
}
func generic[V any](v V) (r V)     { r = v; return }
func genericPtr[V any](p *V) (r V) { r = *p; return }
func genericMap[V any](m map[string]V) (r V, ok bool) {
	r, ok = m["k"]
	return
}
func genericSlice[V any](xs []V) (r V) {
	for _, r = range xs {
	}
	return
}

func main() {
	src := A{1, 2, 3}
	h := &H{arr: A{1, 2, 3}, s: S{a: [2]int{1, 2}, n: 3}, m: map[string]A{"k": {1, 2, 3}}, xs: []A{{1, 2, 3}, {4, 5, 6}}}
	h.p = &h.arr
	show := func(name string, r A) {
		r[0] += 100
		fmt.Println(name, r, src, h.arr, h.s, h.m, h.xs, *h.p)
	}
	show("fromParam", fromParam(src))
	show("fromPtr", fromPtr(&src))
	show("fromField", fromField(h))
	show("fromSlice", fromSlice(h.xs, 1))
	show("fromMap", fromMap(h.m))
	{
		r, ok := fromMapOk(h.m)
		r[1] += 100
		show(fmt.Sprint("fromMapOk ", r, ok), r)
		s := fromFieldS(h)
		s.a[0] += 100
		in := fromInner(h)
		in[1] += 100
		fmt.Println("fromFieldS", s, in, h.s)
	}
	{
		ch := make(chan A, 3)
		ch <- src
		ch <- src
		ch <- src
		a := fromChan(ch)
		a[0] = 9
		b, ok := fromChanOk(ch)
		b[1] = 9
		c, ok2 := fromSelect(ch)
		c[2] = 9
		d, ok3 := fromSelect(ch)
		d[0] = 7
		e, _ := fromSelect(ch)
		fmt.Println("chan", a, b, ok, c, ok2, d, ok3, e, src)
	}
	{
		var x any = src
		a := fromAny(x)
		a[0] = 9
		b, ok := fromAnyOk(x)
		b[1] = 9
		c := fromSwitch(x)
		c[2] = 9
		d := fromSwitch(&src)
		d[0] = 8
		e, nok := fromAnyOk(5)
		e[0] = 1
		f, _ := fromAnyOk(5)
		fmt.Println("any", a, b, ok, c, d, e, nok, f, x, src)
	}
	{
		a := fromRange(h.xs)
		a[0] = 9
		i, b := fromRangeArr([2]A{src, {7, 8, 9}})
		b[1] = 0
		k, c := fromRangeMap(h.m)
		c[2] = 9
		fmt.Println("range", a, i, b, k, c, h.xs, h.m, src)
	}
	{
		r, q := fromTuple(h)
		r[0], q.a[0] = 9, 9
		x, y := swapped(src, A{7, 8, 9})
		x[1], y[1] = 0, 0
		fmt.Println("tuple", r, q, x, y, h.arr, h.s, src)
	}
	show("fromCall", fromCall(h))
	show("fromClosure", fromClosure(h))
	show("fromRecv", fromRecv(*h))
	show("val", h.val())
	show("ptr", h.ptr())
	show("valDeref", (*h).val())
	{
		s, n := h.valS()
		s.a[1] = 9
		fmt.Println("valS", s, n, h.s)
	}
	show("fromCond t", fromCond(h, true))
	show("fromCond f", fromCond(h, false))
	g := [2]A{{1, 2, 3}, {4, 5, 6}}
	show(fmt.Sprint("fromElem2 ", g), fromElem2(&g, 1))
	show("fromConv", fromConv(src))
	show("param", param(src))
	{
		r, u := paramNamed(src)
		r[0], u[1] = 9, 9
		v := fromVar()
		v[2] = 9
		fmt.Println("paramNamed", r, u, v, fromVar(), src, g)
	}
	show("generic", generic(src))
	show("genericPtr", genericPtr(&src))
	show("genericPtr field", genericPtr(&h.arr))
	{
		r, ok := genericMap(h.m)
		r[0] = 9
		z, zok := genericMap(map[string]A{})
		z[1] = 9
		z2, _ := genericMap(map[string]A{})
		s := genericSlice(h.xs)
		s[2] = 9
		gsv := generic(h.s)
		gsv.a[0] = 9
		gi, _ := genericMap(map[string]int{"k": 4})
		fmt.Println("genericMap", r, ok, z, zok, z2, s, gsv, gi, h.m, h.xs, h.s)
	}
}
