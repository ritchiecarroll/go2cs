package main

import (
	"fmt"

	"ForeignDefinedEmbedNames/lib3"
	"ForeignDefinedEmbedNames/own"
)

type m0O struct{ id int }
type M13 struct{ m0O }
type M23 struct {
	lib3.AD9
	*lib3.AD16
	*M13
}
type M33[T any] struct {
	*M23
	v T
}
type plainO struct {
	lib3.A9
	M13
}

type M40 struct{ own.B19 }
type M41 own.B19
type M42 M40
type M43 struct{ M41 }

func (v M42) ID2() int { return v.ID }

type S struct{ inO }
type inO struct{ Name string }

func (s *S) Name() string { return "S.Name" }

type T struct{ S }
type U S
type V struct{ U }

func NewM23() M23 { return M23{lib3.AD9{}, lib3.New16("a"), &M13{m0O{7}}} }

func ownMethods() {
	v := own.NewB19()
	out := v.Kind()
	f := v.Kind
	out += f()
	g := v.Tag
	fmt.Println(out, g(), v.AD16.Kind, v.AD16.Tag)
	b := own.NewBD18()
	f = b.Kind
	fmt.Println(f(), b.Kind(), own.Method())
	bb := own.BD19(*b)
	bb.Kind += "?"
	pb := &bb
	pb.Kind += "?"
	fmt.Println(bb.Kind)
	b20 := own.NewB20()
	f = b20.Tag
	fmt.Println(f(), b20.Tag())

	m := NewM23()
	q := &m
	_ = q.id
	q.id = 9003
	m.id++
	fmt.Println(m.id, q.id, m.M13.id)
	m3 := M33[int]{&m, 1}
	q3 := &m3
	q3.id++
	m3.id++
	fmt.Println(m3.id, q3.id, m.id)
	p := plainO{M13: M13{m0O{3}}}
	pp := &p
	pp.id++
	p.id++
	fmt.Println(p.id, pp.id)

	m4 := M40{*v}
	f = m4.Kind
	p4 := &m4
	h := p4.Kind
	fmt.Println(f(), h(), m4.B19.AD16.Kind)
	m5 := M41(*v)
	m5.Kind += "1"
	p5 := &m5
	p5.Kind += "2"
	m5.Tag += "3"
	fmt.Println(m5.Kind, m5.Tag, v.AD16.Kind)
	m6 := M42(m4)
	f = m6.Kind
	fmt.Println(f(), m6.ID2())
	m7 := M43{m5}
	m7.Kind += "4"
	p7 := &m7
	p7.Kind += "5"
	fmt.Println(m7.Kind)

	s := S{inO{"in"}}
	f = s.Name
	ps := &s
	k := ps.Name
	t := T{s}
	l := t.Name
	pt := &t
	n := pt.Name
	fmt.Println(f(), k(), l(), n(), t.inO.Name, s.Name())
	u := U(s)
	u.Name += "u"
	pu := &u
	pu.Name += "p"
	w := V{u}
	w.Name += "w"
	pw := &w
	pw.Name += "x"
	fmt.Println(u.Name, w.Name)
}
