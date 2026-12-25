package main

import (
	"fmt"
	"sync/atomic"
)

type Leaf struct{ a, b int }
type PL struct {
	Leaf
	c int
	arr [2]int
	n atomic.Int32
}
type P1 struct{ *PL }        // ptr only
type V1 struct{ P1 }         // value -> ptr
type V2 struct{ V1; z int }  // value -> value -> ptr
type PP struct{ *P1 }        // ptr -> ptr
type G struct{ v V1; vs []V1; pv *V1; m map[string]*V1 }

func a1(x *P1) *int { return &x.a }
func a2(x *P1) *int { return &x.c }
func b1(x *V1) *int { return &x.a }
func b2(x *V1) *int { return &x.c }
func b3(x *V1) *int { return &x.arr[1] }
func b4(x *V1) *[2]int { return &x.arr }
func b5(x V1) *int { return &x.c }
func c1(x *V2) *int { return &x.c }
func c2(x *PP) *int { return &x.c }
func c3(x *V1) *int { return &x.P1.c }
func c4(x *V1) *int { return &x.PL.c }
func c5(x *V1) *atomic.Int32 { return &x.n }
func c6(x *V1) func(int32) int32 { return x.n.Add }

var gv V1

func main() {
	mk := func(i int) *PL { return &PL{Leaf{i, i}, i, [2]int{i, i}, atomic.Int32{}} }
	o := mk(1)
	p := &P1{o}
	v := &V1{P1{o}}
	v2 := &V2{V1: V1{P1{o}}}
	pp := &PP{&P1{o}}
	gv = V1{P1{o}}
	g := &G{*v, []V1{*v}, v, map[string]*V1{"k": v}}
	loc := V1{P1{o}}
	ps := []*int{a1(p), a2(p), b1(v), b2(v), b3(v), &b4(v)[1], b5(*v), c1(v2), c2(pp), c3(v), c4(v), &gv.c, &g.v.c, &g.vs[0].c, &g.pv.c, &g.m["k"].c, &loc.c, &loc.a}
	at, ad := c5(v), c6(v)
	want := []*int{&o.a, &o.c, &o.a, &o.c, &o.arr[1], &o.arr[1], &o.c, &o.c, &o.c, &o.c, &o.c, &o.c, &o.c, &o.c, &o.c, &o.c, &o.c, &o.a}
	for i := range ps {
		fmt.Print(i, ps[i] == want[i], " ")
	}
	fmt.Println()
	n := mk(2)
	p.PL, v.PL, v2.PL, gv.PL, g.v.PL, g.vs[0].PL, loc.PL = n, n, n, n, n, n, n
	pp.P1.PL = n
	for i := range ps {
		fmt.Print(i, ":", *ps[i], " ")
	}
	at.Add(5)
	ad(5)
	fmt.Println(o.n.Load(), n.n.Load())
}
