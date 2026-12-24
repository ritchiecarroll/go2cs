package main

import (
	"fmt"

	"ForeignDefinedEmbedNames/lib"
	"ForeignDefinedEmbedNames/lib2"
)

type low struct{ id int }
type mid struct{ low }
type b struct {
	mid
	lib.Def
}
type b2 struct {
	mid
	lib.Def2
}
type b3 struct {
	mid
	*lib.Def
}
type b4 struct {
	mid
	lib2.D
}
type myDef lib.Def
type b5 struct {
	mid
	myDef
}

type x lib.MD
type x2 x
type px lib.PMD
type xo lib.Own
type xe lib2.E
type xg lib2.G
type hx struct{ x }
type hm struct{ lib.MD }
type hmLow struct {
	hm
	deep
}
type y lib.Wrap

func (v y) Kind() string { return "y" }

type y2 y
type y3 struct{ y2 }
type y4 struct{ y }
type plain struct {
	mid
	lib.Base
}
type d1 lib.Base
type d2 d1
type d3 struct{ d2 }

type deep struct{ deep1 }
type deep1 struct{ deep2 }
type deep2 struct{ Kind string }

type kinder interface{ Kind() string }

func main() {
	foreign()
	definedLocal()
	embeddedLocal()
	generic()
	ownMethods()
	throughPointers()
}

func foreign() {
	v := b{mid{low{8}}, lib.NewDef("def")}
	fmt.Println(v.id, v.Name)
	v.id = 80
	pv := &v
	pv.id++
	pv.Name += "+"
	fmt.Println(v.mid.low.id, lib.ID(v.Def), v.Name)
	v2 := b2{mid{low{8}}, lib.Def2(lib.NewDef("def2"))}
	v2.id++
	p2 := &v2
	p2.id++
	fmt.Println(v2.id, v2.mid.id, v2.Name, lib.ID(lib.Def(v2.Def2)))
	d := lib.NewDef("ptr")
	v3 := b3{mid{low{8}}, &d}
	v3.id++
	p3 := &v3
	p3.id++
	p3.Name += "+"
	fmt.Println(v3.id, v3.mid.id, d.Name, lib.ID(d))
	v4 := b4{mid{low{8}}, lib2.D{Name: "d"}}
	p4 := &v4
	p4.id++
	fmt.Println(v4.id, p4.Name)
	v5 := b5{mid{low{8}}, myDef(lib.NewDef("my"))}
	p5 := &v5
	p5.id++
	v5.id++
	fmt.Println(v5.id, p5.Name, lib.ID(lib.Def(v5.myDef)))

	a := x(lib.NewMD(1))
	a.Kind++
	pa := &a
	pa.Kind++
	q := &pa.Kind
	*q++
	fmt.Println(a.Kind, lib.MD(a).Kind(), lib.MD(a).Kinds())
	a2 := x2(a)
	a2.Kind++
	pa2 := &a2
	pa2.Kind++
	fmt.Println(a2.Kind)
	pm := px(lib.NewPMD(5))
	pm.Kind++
	pp := &pm
	pp.Kind++
	fmt.Println(pm.Kind)
	o := xo{lib.Inner{Kind: 3}}
	o.Kind++
	po := &o
	po.Kind++
	fmt.Println(o.Kind)
	e := xe(lib2.NewE(9))
	e.Kind++
	pe := &e
	pe.Kind++
	fmt.Println(e.Kind)
	g := xg(lib2.G{lib.NewMD(6)})
	pg := &g
	fmt.Println(g.Kind(), pg.Kind(), g.Inner.Kind)
	h := hx{a}
	h.Kind++
	ph := &h
	ph.Kind++
	fmt.Println(h.Kind)
	yv := y{lib.Inner{Kind: 20}}
	yw := y2(yv)
	yw.Kind++
	py := &yw
	py.Kind++
	qy := &py.Kind
	*qy++
	y3v := y3{yw}
	y3v.Kind++
	py3 := &y3v
	py3.Kind++
	y4v := y4{yv}
	py4 := &y4v
	py4.Inner.Kind++
	fmt.Println(yv.Kind(), yw.Kind, y3v.Kind, y4v.Kind(), py4.Kind(), y4v.Inner.Kind)
	pl := plain{mid: mid{low{30}}}
	pl.id++
	ppl := &pl
	ppl.id++
	ppl.Name = "plain"
	fmt.Println(pl.id, pl.Name)
	dd := d3{d2{Name: "d3"}}
	pd := &dd
	pd.Name += "!"
	dd.d2.Name += "?"
	fmt.Println(dd.Name)
	m := hmLow{hm: hm{lib.NewMD(4)}}
	m.deep.Kind = "deep"
	pm2 := &m
	pm2.deep2.Kind += "!"
	fmt.Println(m.Kind(), pm2.Kind(), m.Inner.Kind, m.deep.Kind)
	for _, k := range []kinder{lib.NewMD(1), m, pm2, g, pg} {
		fmt.Print(k.Kind(), " ")
	}
	fmt.Println()
	hidden()
}
