package main

import (
	"fmt"

	"example.com/probe/lib"
)

type low struct{ id int }
type mid struct{ low }
type a struct {
	mid
	lib.DB[int]
}
type x lib.DB[string]
type x2[T any] lib.DB[T]
type x3 x2[int]
type x4 struct {
	mid
	lib.DB[string]
}
type x5 struct{ x3 }
type x6 struct{ x4 }
type di lib.DI
type x7 struct {
	mid
	di
}

type lbox[T any] struct{ lin[T] }
type lin[T any] struct{ Kind T }
type ldb[T any] lbox[T]

func (l ldb[T]) Kind() string { return "ldb" }

type l2[T any] ldb[T]
type l3 l2[int]
type l4 struct{ ldb[int] }
type l5 struct{ l2[string] }

func main() {
	v := a{mid{low{8}}, lib.NewDB(3)}
	v.id++
	pv := &v
	pv.id++
	pv.Val++
	v.Val++
	fmt.Println(v.id, v.mid.id, lib.ID(v.DB), v.Val, v.Kind(), pv.Kind(), v.Inner.Kind)
	s := x(lib.NewDB("s"))
	s.Kind += "1"
	ps := &s
	ps.Kind += "2"
	fmt.Println(s.Kind, s.Val, lib.DB[string](s).Kind())
	t := x2[int](lib.NewDB(5))
	t.Kind++
	pt := &t
	pt.Kind++
	u := x3(t)
	u.Kind++
	pu := &u
	pu.Kind++
	q := &pu.Kind
	*q++
	fmt.Println(t.Kind, u.Kind, u.Val)
	w := x4{mid{low{1}}, lib.NewDB("w")}
	w.id++
	pw := &w
	pw.id++
	w.Inner.Kind += "1"
	pw.Inner.Kind += "2"
	fmt.Println(w.id, w.Kind(), w.Inner.Kind, w.Val)
	z := x5{u}
	z.Kind++
	pz := &z
	pz.Kind++
	y := x6{w}
	y.Inner.Kind += "3"
	y.id++
	py := &y
	py.Inner.Kind += "4"
	py.id++
	fmt.Println(z.Kind, y.Kind(), y.Inner.Kind, y.id)
	d := x7{mid{low{40}}, di(lib.NewDI(9))}
	d.id++
	d.Kind++
	pd := &d
	pd.id++
	pd.Kind++
	fmt.Println(d.id, d.Kind, d.Val)
	l := ldb[int]{lin[int]{1}}
	m := l2[int](l)
	m.Kind++
	pm := &m
	pm.Kind++
	n := l3(m)
	n.Kind++
	pn := &n
	pn.Kind++
	o := l4{l}
	po := &o
	po.lin.Kind++
	p := l5{l2[string]{lin[string]{"p"}}}
	p.Kind += "1"
	pp := &p
	pp.Kind += "2"
	fmt.Println(l.Kind(), m.Kind, n.Kind, o.Kind(), po.Kind(), o.lin.Kind, p.Kind)
}
