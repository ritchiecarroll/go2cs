package main

import (
	"fmt"

	"ForeignDefinedEmbedNames/lib"
)

type lowG struct{ id int }
type midG struct{ lowG }
type aG struct {
	midG
	lib.DB[int]
}
type xG lib.DB[string]
type x2G[T any] lib.DB[T]
type x3G x2G[int]
type x4G struct {
	midG
	lib.DB[string]
}
type x5G struct{ x3G }
type x6G struct{ x4G }
type diG lib.DI
type x7G struct {
	midG
	diG
}

type lboxG[T any] struct{ linG[T] }
type linG[T any] struct{ Kind T }
type ldbG[T any] lboxG[T]

func (l ldbG[T]) Kind() string { return "ldb" }

type l2G[T any] ldbG[T]
type l3G l2G[int]
type l4G struct{ ldbG[int] }
type l5G struct{ l2G[string] }

func generic() {
	v := aG{midG{lowG{8}}, lib.NewDB(3)}
	v.id++
	pv := &v
	pv.id++
	pv.Val++
	v.Val++
	fmt.Println(v.id, v.midG.id, lib.IDOf(v.DB), v.Val, v.Kind(), pv.Kind(), v.GInner.Kind)
	s := xG(lib.NewDB("s"))
	s.Kind += "1"
	ps := &s
	ps.Kind += "2"
	fmt.Println(s.Kind, s.Val, lib.DB[string](s).Kind())
	t := x2G[int](lib.NewDB(5))
	t.Kind++
	pt := &t
	pt.Kind++
	u := x3G(t)
	u.Kind++
	pu := &u
	pu.Kind++
	q := &pu.Kind
	*q++
	fmt.Println(t.Kind, u.Kind, u.Val)
	w := x4G{midG{lowG{1}}, lib.NewDB("w")}
	w.id++
	pw := &w
	pw.id++
	w.GInner.Kind += "1"
	pw.GInner.Kind += "2"
	fmt.Println(w.id, w.Kind(), w.GInner.Kind, w.Val)
	z := x5G{u}
	z.Kind++
	pz := &z
	pz.Kind++
	y := x6G{w}
	y.GInner.Kind += "3"
	y.id++
	py := &y
	py.GInner.Kind += "4"
	py.id++
	fmt.Println(z.Kind, y.Kind(), y.GInner.Kind, y.id)
	d := x7G{midG{lowG{40}}, diG(lib.NewDI(9))}
	d.id++
	d.Kind++
	pd := &d
	pd.id++
	pd.Kind++
	fmt.Println(d.id, d.Kind, d.Val)
	l := ldbG[int]{linG[int]{1}}
	m := l2G[int](l)
	m.Kind++
	pm := &m
	pm.Kind++
	n := l3G(m)
	n.Kind++
	pn := &n
	pn.Kind++
	o := l4G{l}
	po := &o
	po.linG.Kind++
	p := l5G{l2G[string]{linG[string]{"p"}}}
	p.Kind += "1"
	pp := &p
	pp.Kind += "2"
	fmt.Println(l.Kind(), m.Kind, n.Kind, o.Kind(), po.Kind(), o.linG.Kind, p.Kind)
}
