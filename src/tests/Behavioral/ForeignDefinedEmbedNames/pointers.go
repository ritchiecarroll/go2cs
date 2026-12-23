package main

import (
	"fmt"

	"ForeignDefinedEmbedNames/lib3"
	"ForeignDefinedEmbedNames/own"
)

type l0P struct{ ID int }
type l1P struct{ l0P }
type DP l1P
type zP struct{ l0P }
type z1P struct{ zP }
type z2P struct{ z1P }
type XPP struct {
	DP
	z2P
}
type XPQ struct {
	*DP
	z2P
}

type w1P struct{ lib3.D4 }
type w2P struct{ w1P }
type AP struct {
	own.Top
	w2P
}
type BP struct {
	own.Def
	w2P
}
type CP struct {
	own.PT
	w2P
}
type n0P struct{ V int }
type n1P struct{ n0P }
type n2P struct{ n1P }
type n3P struct{ n2P }
type n4P struct{ n3P }
type FP struct {
	own.Top
	n4P
}
type GP struct {
	*own.Def
	n4P
}

type o1P struct{ ID int }
type o2P struct{ o1P }
type o3P struct{ o2P }
type o4P struct{ o3P }
type overDef struct {
	own.PubDef
	o4P
}
type overPtr struct {
	own.PtrDef
	o4P
}
type overDeep struct {
	own.PubDeep
	o3P
}
type onlyDeep struct{ own.PubDeep }

func throughPointers() {
	x := XPP{}
	x.z2P.ID = 100
	x.ID = 1
	p := &x
	p.ID++
	fmt.Println(x.ID, p.ID, x.z2P.ID)
	xp := XPQ{DP: &DP{}}
	q := &xp
	q.ID = 7
	fmt.Println(xp.ID, q.ID, xp.z2P.ID)
	a := AP{}
	pa := &a
	pa.ID = 5
	a.ID++
	fmt.Println(a.ID, pa.ID, a.Top.ID, a.w2P.ID)
	b := BP{}
	pb := &b
	pb.ID = 5
	b.ID++
	fmt.Println(b.ID, pb.ID, b.Def.ID, b.w2P.ID)
	c := CP{PT: own.NewPT()}
	pc := &c
	pc.ID++
	c.ID++
	fmt.Println(c.ID, pc.ID, c.PT.ID, c.w2P.ID)
	f := FP{}
	pf := &f
	pf.V = 3
	f.V++
	fmt.Println(f.V, pf.V, f.Top.V, f.n4P.V)
	g := GP{Def: &own.Def{}}
	pg := &g
	pg.V = 3
	g.V++
	r := &pg.V
	*r++
	fmt.Println(g.V, pg.V, g.Def.V, g.n4P.V)
	e := own.NewPE()
	pe := &e
	pe.ID++
	e.V++
	fmt.Println(e.ID, pe.ID, pe.V, pe.Note)

	od := overDef{own.NewPubDef(), o4P{o3P{o2P{o1P{9}}}}}
	pd := &od
	od.ID = 20
	fmt.Println(pd.ID, od.ID, od.o4P.ID)
	pd.ID = 21
	pd.V++
	fmt.Println(pd.ID, od.ID, od.Get(), od.o4P.ID, pd.V)
	op := overPtr{PtrDef: own.NewPtrDef()}
	pp := &op
	pp.ID = 5
	op.ID++
	fmt.Println(pp.ID, op.ID, op.o4P.ID)
	oe := overDeep{own.NewPubDeep(), o3P{o2P{o1P{8}}}}
	po := &oe
	po.ID++
	oe.ID++
	fmt.Println(po.ID, oe.ID, oe.PubDeep.ID, oe.o3P.ID, po.V)
	on := onlyDeep{own.NewPubDeep()}
	pn := &on
	pn.ID++
	fmt.Println(pn.ID, on.ID)
}
