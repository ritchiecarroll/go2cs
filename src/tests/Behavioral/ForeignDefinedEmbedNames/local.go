package main

import "fmt"

type innerL struct{ Mark int }

type wrapL struct{ innerL }

type namedL wrapL

func (n namedL) Mark() string { return "method" }

type outerL namedL
type outer2L outerL

type ptrsL struct{ *innerL }
type pnamedL ptrsL

func (n *pnamedL) Mark() string { return "pmethod" }

type pouterL pnamedL

type ownL struct{ innerL }

func (o ownL) Mark() string { return "own" }

type overL ownL

func definedLocal() {
	n := namedL{innerL{1}}
	fmt.Println(n.Mark(), n.innerL.Mark)
	o := outerL(n)
	o.Mark++
	p := &o
	p.Mark++
	*(&o.Mark) += 1
	q := &p.Mark
	*q++
	fmt.Println(o.Mark, p.Mark, namedL(o).Mark(), o)
	o2 := outer2L(o)
	o2.Mark++
	fmt.Println(o2.Mark, o.Mark)
	po := pouterL{&innerL{5}}
	po.Mark++
	pp := &po
	pp.Mark++
	r := &pp.Mark
	*r++
	pn := pnamedL(po)
	fmt.Println(po.Mark, pp.Mark, pn.Mark())
	v := overL{innerL{7}}
	v.Mark++
	pv := &v
	pv.Mark++
	*(&v.Mark) += 1
	fmt.Println(v.Mark, ownL(v).Mark())
}
