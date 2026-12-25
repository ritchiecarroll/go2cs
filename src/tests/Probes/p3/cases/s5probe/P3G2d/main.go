package main

import (
	"fmt"

	"P3G2d/lib"
)

type PP interface{ Get() **int }
type SecondP interface{ Second() *int }
type SliceP interface{ Get() []*int }
type MapP interface{ Get() map[string]*int }
type FuncP interface{ Get() func(*int) int }
type ChanP interface{ Get() chan *int }
type BoxP interface{ Get() *lib.Box[*int] }
type PairP interface {
	First() *int
	Second() map[string]*int
}

type V4 struct{ *lib.Box[**int] }
type V5 struct{ *lib.Box[[]*int] }
type V6 struct{ *lib.Box[map[string]*int] }
type V7 struct{ *lib.Box[func(*int) int] }
type V8 struct{ *lib.Box[chan *int] }
type V9 struct {
	*lib.Pair[*int, map[string]*int]
}
type V11 struct{ *lib.Box[*lib.Box[*int]] }

func main() {
	n := 1
	p := &n

	v4 := V4{&lib.Box[**int]{V: &p}}
	var g4 PP = v4
	**g4.Get() = 40
	fmt.Println("v4", n, *v4.Box.V == p, **v4.Get())

	v5 := V5{&lib.Box[[]*int]{V: []*int{p}}}
	var g5 SliceP = v5
	*g5.Get()[0] = 50
	fmt.Println("v5", n, len(v5.Get()))

	v6 := &V6{&lib.Box[map[string]*int]{V: map[string]*int{"k": p}}}
	var g6 MapP = v6
	*g6.Get()["k"] = 60
	fmt.Println("v6", n, len(v6.Get()))

	v7 := V7{&lib.Box[func(*int) int]{V: func(q *int) int { return *q + 1 }}}
	var g7 FuncP = v7
	fmt.Println("v7", g7.Get()(p), v7.Get()(p))

	c := make(chan *int, 1)
	v8 := V8{&lib.Box[chan *int]{V: c}}
	var g8 ChanP = v8
	g8.Get() <- p
	fmt.Println("v8", *<-v8.Get())

	v9 := V9{&lib.Pair[*int, map[string]*int]{A: p, B: map[string]*int{"k": p}}}
	var g9 PairP = v9
	*g9.First() = 90
	fmt.Println("v9", n, *g9.Second()["k"], v9.First() == p)

	v11 := V11{&lib.Box[*lib.Box[*int]]{V: &lib.Box[*int]{V: p}}}
	var g11 BoxP = v11
	*g11.Get().Get() = 110
	fmt.Println("v11", n, v11.Self().V.V == p)

	h1 := &lib.H1{Box: lib.Box[*int]{V: p}}
	var gh lib.PGetter = h1
	*gh.Get() = 120
	fmt.Println("h1", n, lib.Use(h1), *h1.V)

	h2 := lib.H2{Pair: &lib.Pair[string, *int]{A: "x", B: p}}
	var sh SecondP = h2
	*sh.Second() = 130
	fmt.Println("h2", n, h2.First(), *h2.B)

	h3 := lib.H3{Box: &lib.Box[**int]{V: &p}}
	var ph PP = h3
	**ph.Get() = 140
	fmt.Println("h3", n, *h3.Self().V == p, **h3.V)
}
