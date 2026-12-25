// Promoted calls through embeds whose names meet type names in several ways.
package main

import (
	"fmt"

	"P54C/far"
	"P54C/in"
	"P54C/mid"
)

// the start type has the name of a deeper hop that does not collide with its own struct
type T struct{ mid.A }

// every hop has the name of its struct, four deep
type Header struct{ far.Header }

// the start type's name meets the second hop only
type A struct{ mid.T }

// a type parameter with the name of the embed
type G[Header any] struct {
	mid.Header
	v Header
}

func (g *G[Header]) fill(v Header) int { g.v = v; g.Set("g"); return g.Len() }

type AH = mid.Header

type WA struct{ AH }

type D mid.Header

type object struct{ n int }

func (o *object) bump() int { o.n++; return o.n }

type base struct{ object }

type outer struct {
	base
	*in.T
}

type PV struct{ mid.PH }

type FT struct{ far.T }

type ZZ struct{ mid.Zed }

type GB struct{ mid.Box[int] }

type Elems struct {
	arr [2]Header
	sl  []T
	m   map[string]*A
}

func local() string {
	type Header struct{ mid.Header }
	type inner struct{ Header }
	var h Header
	h.Set("l1").Set("l2")
	var i inner
	i.Set("i1")
	p := &i
	p.Set("i2")
	var a struct{ mid.Header }
	a.Set("a1")
	pa := &a
	pa.Set("a2")
	return fmt.Sprint(h.Len(), h.All(), i.Len(), i.All(), a.Len(), pa.All())
}

func viaPtr(t *T, h *Header, a *A) string {
	(*t).Inc()
	(*t).Inc()
	f := t.Inc
	f()
	defer h.Set("deferred")
	h.Set("p1").Set("p2")
	h.Header.Set("p3")
	h.Header.Header.Set("p4")
	h.Header.Header.Header.Set("p5")
	a.Inc()
	a.T.Inc()
	a.T.A.Inc()
	g := a.Get
	return fmt.Sprint(t.Get(), t.N, h.Len(), a.N, g(), a.T.T.N)
}

type setter interface {
	Set(k string) *in.Header
	Len() int
}

func main() {
	var t T
	var h Header
	var a A
	fmt.Println(1, viaPtr(&t, &h, &a), t.N, h.All(), a.Get())
	f2 := t.Inc
	f2()
	h.Set("v1")
	a.Inc()
	fmt.Println(2, t.N, h.Len(), a.N, t.A.T.N, h.Header.Header.Header.Len())
	g := G[int]{}
	gp := &G[string]{}
	fmt.Println(3, g.fill(7), gp.fill("s"), g.v, gp.v, g.All(), gp.Set("x").Len())
	var w WA
	w.Set("w")
	var d D
	d.Set("d")
	(&d).Set("d2")
	fmt.Println(4, w.Len(), w.AH.All(), d.Len(), d.Header.All())
	o := outer{T: &in.T{}}
	o.bump()
	(&o).bump()
	o.Inc()
	ob := o.bump
	fmt.Println(5, ob(), o.n, o.N, o.base.object.n)
	pv := PV{mid.PH{Header: &in.Header{}}}
	pv.Set("pv")
	ft := &FT{far.T{T: &mid.T{}}}
	ft.Inc()
	ft.T.Inc()
	var zz ZZ
	gb := GB{}
	gb.Set("gb")
	fmt.Println(6, pv.Len(), pv.PH.Header.All(), ft.Get(), ft.N, zz.Name(), (&zz).Name(), gb.Len(), gb.V)
	e := Elems{sl: []T{{}, {}}, m: map[string]*A{"k": {}}}
	e.arr[1].Set("e1")
	e.sl[0].Inc()
	e.m["k"].Inc()
	pe := &e
	pe.arr[0].Set("e0").Set("e00")
	pe.sl[1].Inc()
	for i := range e.arr {
		e.arr[i].Set("r")
	}
	for _, s := range []setter{&h, &e.arr[0], gp, &w, &pv} {
		s.Set("i")
		fmt.Print(s.Len(), " ")
	}
	m1 := (*Header).Set
	m1(&h, "m1")
	m2 := (*T).Inc
	fmt.Println(7, e.arr[0].All(), e.arr[1].Len(), e.sl[0].N, e.sl[1].Get(), e.m["k"].N, m2(&t), h.Len())
	fmt.Println(8, local())
	fmt.Printf("9 %+v %+v\n", t, a)
}
