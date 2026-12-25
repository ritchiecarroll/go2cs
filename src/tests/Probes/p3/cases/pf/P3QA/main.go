package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"P3QA/lib"
	"P3QA/lib2"
)

type inner struct {
	Kind string
	N    int
}

type own struct {
	inner
	ID int
}

func (o own) Kind() string { return "own:" + o.inner.Kind }

type top struct {
	own
	Z int
}

type topP struct {
	*own
	Z int
}

type ownD own

type overOwnD struct {
	ownD
	Q int
}

type g[T any] struct {
	inner
	V T
}

func (x *g[T]) Kind() string { return "g:" + x.inner.Kind }

type m struct {
	lib.S
	Z int
}

type mp struct {
	*lib.S
	Z int
}

type md lib.S

type me struct {
	md
	Z int
}

type wd lib2.W

type mw struct {
	lib2.W
	Z int
}

type msd struct {
	lib2.SD
	Z int
}

type gi struct {
	lib.G[int]
	Z int
}

type gd lib.G[string]

func main() {
	// 1: all in one package
	o := own{inner{"a", 1}, 2}
	po := &o
	po.inner.Kind = "a+"
	po.N++
	f := o.Kind
	fp := po.Kind
	fmt.Println(1, o.Kind(), po.Kind(), f(), fp(), o.inner.Kind, o.N, po.N, po.ID)
	t := top{o, 9}
	pt := &t
	pt.N += 10
	pt.own.inner.Kind = "t"
	ft := pt.Kind
	fmt.Println(2, t.Kind(), pt.Kind(), ft(), t.N, pt.N, t.ID, pt.own.ID, t.own.inner.Kind)
	tp := topP{&o, 8}
	ptp := &tp
	ptp.N = 40
	fmt.Println(3, tp.Kind(), ptp.Kind(), tp.N, o.N, ptp.ID, ptp.inner.Kind)
	d := ownD(o)
	pd := &d
	pd.Kind = "d"
	pd.N = 5
	fmt.Println(4, d.Kind, pd.Kind, d.N, d.ID, o.Kind())
	od := overOwnD{d, 6}
	pod := &od
	pod.Kind += "!"
	pod.N++
	fmt.Println(5, od.Kind, pod.Kind, od.N, pod.ID, od.ownD.Kind, d.Kind)
	gg := g[int]{inner{"gk", 2}, 4}
	pg := &gg
	pg.N = 6
	fmt.Println(6, gg.Kind(), pg.Kind(), gg.N, pg.V, pg.inner.Kind)

	// 2: another package's struct that declares the method
	s := lib.NewS("s")
	ps := &s
	ps.Inner.Kind = "s+"
	ps.N = 30
	fs := ps.Kind
	fmt.Println(7, s.Kind(), ps.Kind(), fs(), s.N, ps.ID, s.Inner.Kind, lib.Show(s), lib.Show(ps))
	mm := m{s, 1}
	pm := &mm
	pm.N++
	pm.S.Inner.Kind = "m"
	fm := pm.Kind
	fmt.Println(8, mm.Kind(), pm.Kind(), fm(), mm.N, pm.ID, pm.Inner.Kind, lib.Show(mm), lib.Show(pm), s.N)
	mq := mp{&s, 2}
	pq := &mq
	pq.N = 50
	pq.Inner.Kind = "mp"
	fmt.Println(9, mq.Kind(), pq.Kind(), s.N, pq.ID, s.Kind(), lib.Show(mq))
	dd := md(s)
	pdd := &dd
	pdd.Kind = "md"
	pdd.N--
	fmt.Println(10, dd.Kind, pdd.Kind, dd.N, pdd.ID, dd.Inner.Kind, s.Kind())
	ee := me{dd, 3}
	pe := &ee
	pe.Kind = "me"
	pe.N = 60
	fmt.Println(11, ee.Kind, pe.Kind, ee.N, pe.ID, ee.md.Kind, dd.Kind)

	// 3: a third package between
	w := lib2.NewW("w")
	pw := &w
	pw.N = 70
	pw.S.Inner.Kind = "w+"
	fw := pw.Kind
	fmt.Println(12, w.Kind(), pw.Kind(), fw(), w.N, pw.ID, pw.Extra, w.Inner.Kind, lib.Show(w))
	x := wd(w)
	px := &x
	px.N++
	px.Inner.Kind = "wd"
	fx := x.Kind
	fmt.Println(13, x.Kind(), px.Kind(), fx(), x.N, px.ID, px.Extra, w.Kind(), lib.Show(x))
	y := mw{w, 4}
	py := &y
	py.N = 80
	py.Inner.Kind = "mw"
	fmt.Println(14, y.Kind(), py.Kind(), y.N, py.ID, py.Extra, py.Z, lib.Show(y), lib.Show(py))
	wp := lib2.NewWP("wp")
	wp.N = 90
	wp.Inner.Kind += "+"
	fmt.Println(15, wp.Kind(), wp.N, wp.ID, wp.Extra, wp.S.Inner.Kind, lib.Show(wp))
	sd := lib2.NewSD("sd")
	psd := &sd
	psd.Kind += "+"
	psd.N = 91
	fmt.Println(16, sd.Kind, psd.Kind, sd.N, psd.ID, sd.Inner.Kind)
	z := msd{sd, 5}
	pz := &z
	pz.Kind = "msd"
	pz.N = 92
	fmt.Println(17, z.Kind, pz.Kind, z.N, pz.ID, z.SD.Kind, sd.Kind)

	// 4: a pointer-receiver method over a field behind a pointer embed
	p := lib.NewP("n")
	p.Named.Name = "n+"
	p.Seq++
	fn := p.Name
	fmt.Println(18, p.Name(), fn(), p.Seq, p.Tag, p.Named.Name)

	// 5: generic
	gv := gi{lib.G[int]{Inner: lib.Inner{Kind: "gi", N: 1}, V: 2}, 3}
	pgv := &gv
	pgv.N = 93
	pgv.Inner.Kind = "gi+"
	fmt.Println(19, gv.Kind(), pgv.Kind(), gv.N, pgv.V, lib.Show(gv))
	gdv := gd(lib.G[string]{Inner: lib.Inner{Kind: "gd", N: 1}, V: "v"})
	pgd := &gdv
	pgd.Kind = "gd+"
	pgd.N = 94
	fmt.Println(20, gdv.Kind, pgd.Kind, gdv.N, pgd.V)

	// 6: reflect and json
	rt := reflect.TypeOf(s)
	sf, ok := rt.FieldByName("Kind")
	_, mok := rt.MethodByName("Kind")
	fmt.Println(21, sf.Name, sf.Index, ok, mok, rt.NumField(), rt.NumMethod())
	rv := reflect.ValueOf(mm)
	fmt.Println(22, rv.FieldByName("Kind").String(), rv.FieldByName("N").Int(), rv.MethodByName("Kind").Call(nil)[0].String())
	rd := reflect.TypeOf(dd)
	df, dok := rd.FieldByName("Kind")
	_, dmok := rd.MethodByName("Kind")
	fmt.Println(23, df.Index, dok, dmok, rd.NumMethod(), reflect.ValueOf(ee).FieldByName("Kind").String())
	for _, vf := range reflect.VisibleFields(reflect.TypeOf(y)) {
		fmt.Print(vf.Name, vf.Index, " ")
	}
	fmt.Println()
	b1, _ := json.Marshal(s)
	b2, _ := json.Marshal(mm)
	b3, _ := json.Marshal(dd)
	b4, _ := json.Marshal(x)
	fmt.Println(24, string(b1), string(b2), string(b3), string(b4))
	fmt.Printf("25 %+v %+v %+v\n", s, dd, y)
}
