package main

import (
	"fmt"

	"P3QB/lib"
)

type inner struct {
	X    int
	Kind string
}

type mid struct{ inner }

type over struct {
	mid
	ID int
}

func (o over) inner() string { return "over.inner" }

type top struct {
	over
	Z int
}

type od over

type g[T any] struct {
	inner
	V T
}

func (x g[T]) Kind() string { return "g:" + x.inner.Kind }

type gdl[T any] g[T]

type keeper struct {
	inner
	ID int
}

var kept *keeper

// A pointer method that keeps its receiver.
func (k *keeper) Kind() string { kept = k; return "keeper:" + k.inner.Kind }

type kd keeper

type ktop struct {
	keeper
	Z int
}

type wrap struct{ Kind string }

type deep struct{ wrap }

type m2 struct {
	lib.S
	deep
}

type lt struct {
	lib.Over
	Z int
}

type lod lib.Over

type md2 lib.S

func (d md2) Kind() string { return "md2:" + d.Inner.Kind }

type md3 md2

type t3 struct {
	md3
	Z int
}

func main() {
	o := over{mid{inner{1, "k"}}, 2}
	po := &o
	po.X++
	po.mid.inner.Kind = "k+"
	fmt.Println(1, o.inner(), po.inner(), o.X, po.Kind, o.mid.inner.X, po.ID)
	t := top{o, 3}
	pt := &t
	pt.X += 10
	pt.Kind += "t"
	fmt.Println(2, t.inner(), pt.inner(), t.X, pt.Kind, t.over.mid.inner.X, pt.ID, pt.Z)
	d := od(o)
	pd := &d
	pd.inner.X = 20
	pd.Kind = "od"
	pd.inner.Kind += "!"
	fmt.Println(3, d.inner.X, d.X, pd.Kind, d.inner.Kind, pd.ID, d.mid.inner.X)

	gv := gdl[int]{inner{4, "gd"}, 5}
	pgv := &gv
	pgv.Kind += "+"
	pgv.X++
	fmt.Println(4, gv.Kind, pgv.Kind, gv.X, pgv.V, g[int](gv).Kind())

	an := struct {
		over
		Q int
	}{o, 6}
	pan := &an
	pan.X = 30
	fmt.Println(5, an.inner(), an.X, pan.Kind, pan.Q, pan.ID)

	k := keeper{inner{7, "kp"}, 8}
	fmt.Println(6, k.Kind(), kept == &k, k.X, k.ID, k.inner.Kind)
	kdv := kd(k)
	pkd := &kdv
	pkd.Kind = "kd"
	fmt.Println(7, kdv.Kind, pkd.Kind, kdv.X, pkd.ID)
	kt := ktop{k, 9}
	pkt := &kt
	pkt.X = 40
	fmt.Println(8, kt.Kind(), pkt.Kind(), kept == &kt.keeper, kt.X, pkt.ID)

	x := m2{lib.NewS("s"), deep{wrap{"deep"}}}
	px := &x
	px.X = 50
	px.deep.wrap.Kind += "!"
	fmt.Println(9, x.Kind(), px.Kind(), x.X, px.ID, x.Inner.Kind, x.deep.Kind, px.wrap.Kind)

	l := lt{lib.NewOver(), 1}
	pl := &l
	pl.X = 60
	pl.Kind += "+"
	fmt.Println(10, l.Inner(), pl.Inner(), l.X, pl.Kind, pl.ID, l.Mid.Inner.X, l.Over.Mid.Kind)
	ld := lod(lib.NewOver())
	pld := &ld
	pld.Inner.X = 70
	pld.Kind = "lod"
	fmt.Println(11, ld.Inner.X, ld.X, pld.Kind, pld.Inner.Kind, pld.ID, ld.Mid.X)

	a := md2(lib.NewS("a"))
	pa := &a
	pa.Inner.Kind = "a+"
	fa := pa.Kind
	b := md3(a)
	pb := &b
	pb.Kind += "b"
	pb.X = 80
	c := t3{b, 1}
	pc := &c
	pc.Kind += "c"
	pc.X++
	fmt.Println(12, a.Kind(), fa(), b.Kind, pb.Kind, b.X, c.Kind, pc.Kind, c.X, pc.ID, a.Inner.Kind)
}
