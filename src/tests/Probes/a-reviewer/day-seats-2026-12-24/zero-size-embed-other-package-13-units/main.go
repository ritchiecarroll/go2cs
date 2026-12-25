// Pointer methods promoted from another package's zero-size struct.
package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"ze1/lib"
)

type one struct {
	lib.Empty
	flag bool
}

type oneInt struct {
	lib.Empty
	n int64
}

type blanky struct {
	lib.Blank
	flag bool
}

type wide struct {
	lib.BlankWide
	flag bool
}

type zarr struct {
	lib.ZeroArr
	n int32
}

type two struct {
	lib.Empty
	lib.Second
	flag bool
}

type mixed struct {
	lib.Empty
	lib.Full
	s string
}

type mixedLast struct {
	lib.Full
	lib.Empty
}

type keep struct {
	lib.Keeper
	n int
}

type onlyEmpty struct{ lib.Empty }

type withPtr struct {
	lib.Empty
	p *int
}

type deep struct {
	one
	x int
}

type gen[T any] struct {
	lib.Empty
	v T
}

type middle struct {
	a int32
	lib.Empty
	b int32
}

type many struct {
	lib.Many
	b byte
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	l := &lib.Log{}
	v := one{flag: true}
	v.Apply(l)
	p := &v
	p.Apply(l)
	f := v.Apply
	f(l)
	g := (*one).Apply
	g(&v, l)
	var a lib.Applier = &v
	a.Apply(l)
	return fmt.Sprint(l.Lines, v.flag, v.Kind(), p.Kind(), unsafe.Sizeof(v))
}

func u0002() string {
	l := &lib.Log{}
	v := oneInt{n: 1 << 40}
	v.Apply(l)
	v.Empty.Apply(l)
	e := &v.Empty
	e.Apply(l)
	v.Empty = lib.Empty{}
	return fmt.Sprint(l.Lines, v.n, unsafe.Sizeof(v), v)
}

func u0003() string {
	l := &lib.Log{}
	b := blanky{flag: true}
	b.Apply(l)
	w := wide{flag: true}
	w.Apply(l)
	z := zarr{n: 7}
	z.Apply(l)
	return fmt.Sprint(l.Lines, b.flag, w.flag, z.n, z.Len(), unsafe.Sizeof(b), unsafe.Sizeof(w), unsafe.Sizeof(z))
}

func u0004() string {
	l := &lib.Log{}
	t := two{flag: true}
	t.Apply(l)
	t.Mark(l)
	pt := &t
	pt.Mark(l)
	pt.Apply(l)
	return fmt.Sprint(l.Lines, t.flag, unsafe.Sizeof(t))
}

func u0005() string {
	l := &lib.Log{}
	m := mixed{s: "s"}
	m.Apply(l)
	r := fmt.Sprint(m.Bump(), m.Bump(), m.N, m.s)
	ml := mixedLast{}
	ml.Apply(l)
	ml.Bump()
	return r + fmt.Sprint(l.Lines, ml.N, m.Kind(), ml.Kind())
}

func u0006() string {
	h := keep{n: 3}
	k := h.Keep()
	again := h.Keep()
	other := &h.Keeper
	return fmt.Sprint(k == again, k == other, h.IsKept(), k.IsKept(), h.Same(k), k.Same(other), h.n)
}

func u0007() string {
	l := &lib.Log{}
	o := onlyEmpty{}
	o.Apply(l)
	x := 4
	w := withPtr{p: &x}
	w.Apply(l)
	d := deep{one: one{flag: true}, x: 9}
	d.Apply(l)
	d.one.Apply(l)
	md := middle{a: 1, b: 2}
	md.Apply(l)
	return fmt.Sprint(l.Lines, *w.p, d.flag, d.x, d.Kind(), md.a, md.b, unsafe.Sizeof(o), unsafe.Sizeof(md))
}

func u0008() string {
	l := &lib.Log{}
	gi := gen[int32]{v: 5}
	gi.Apply(l)
	gs := gen[string]{v: "t"}
	gs.Apply(l)
	gb := &gen[bool]{v: true}
	gb.Apply(l)
	var a lib.Applier = &gi
	a.Apply(l)
	return fmt.Sprint(l.Lines, gi.v, gs.v, gb.v, gi.Kind())
}

func u0009() string {
	l := &lib.Log{}
	xs := []one{{flag: true}, {}}
	xs[0].Apply(l)
	for i := range xs {
		xs[i].Apply(l)
	}
	arr := [2]oneInt{{n: 1}, {n: 2}}
	arr[1].Apply(l)
	m := map[string]*one{"k": {flag: true}}
	m["k"].Apply(l)
	st := struct {
		inner one
		z     int
	}{one{flag: true}, 1}
	st.inner.Apply(l)
	return fmt.Sprint(len(l.Lines), xs[0].flag, xs[1].flag, arr[1].n, m["k"].flag, st.inner.flag, st.z)
}

func u0010() string {
	m := many{b: 9}
	a, b := m.Two(1, "x")
	m.None()
	pm := &m
	c, d := pm.Two(2, "y")
	return fmt.Sprint(a, b, c, d, m.Var(), m.Var(1, 2, 3), pm.Var([]int{1, 2}...), m.b)
}

func u0011() string {
	r := ""
	v, t, g := one{}, two{}, gen[int]{}
	for _, x := range []any{v, &v, t, &t, g, &g, oneInt{}, &oneInt{}, blanky{}, &blanky{}, zarr{}, &zarr{}, mixed{}, &mixed{}, keep{}, &keep{}} {
		_, isApplier := x.(lib.Applier)
		r += fmt.Sprint(reflect.TypeOf(x), reflect.TypeOf(x).NumMethod(), isApplier, ";")
	}
	return r
}

func u0012() string {
	l := &lib.Log{}
	v := one{flag: true}
	c := v
	c.Apply(l)
	c.flag = false
	fn := func(o one) bool { o.Apply(l); return o.flag }
	return fmt.Sprint(v.flag, c.flag, fn(v), v == one{flag: true}, v != c, len(l.Lines), fmt.Sprintf("%v %+v", v, c))
}

func u0013() string {
	l := &lib.Log{}
	v := reflect.ValueOf(&one{flag: true})
	v.MethodByName("Apply").Call([]reflect.Value{reflect.ValueOf(l)})
	k := v.MethodByName("Kind").Call(nil)
	return fmt.Sprint(l.Lines, k[0], v.Elem().Field(1).Bool(), v.Elem().NumField(), v.Elem().Type().Field(0).Name, v.Elem().Type().Field(0).Anonymous)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
}
